// Package server provides MCP server implementation
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"db-agent/api"
	"db-agent/internal/config"
	"db-agent/internal/mcp/audit"
	"db-agent/internal/mcp/auth"
	"db-agent/internal/mcp/tools"
	"db-agent/internal/mysql"
)

// MCPServer MCP服务器
type MCPServer struct {
	config      *config.Config
	logger      *zap.Logger
	registry    *tools.Registry
	rbac        *auth.RBACManager
	auditLogger audit.AuditLogger
	executor    *mysql.Executor
}

// NewMCPServer 创建MCP服务器
func NewMCPServer(cfg *config.Config, logger *zap.Logger) (*MCPServer, error) {
	// 初始化MySQL执行器
	executor, err := mysql.NewExecutor(&cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("初始化MySQL执行器失败: %w", err)
	}

	// 初始化RBAC
	rbac := auth.NewRBACManager(cfg.Auth.Users)

	// 初始化审计日志
	var auditLogger audit.AuditLogger
	if cfg.Audit.Enabled {
		auditLogger, err = audit.NewFileAuditLogger(cfg.Audit.FilePath)
		if err != nil {
			logger.Warn("初始化审计日志失败，使用空日志", zap.Error(err))
			auditLogger = audit.NopAuditLogger{}
		}
	} else {
		auditLogger = audit.NopAuditLogger{}
	}

	// 创建工具注册表
	registry := tools.NewRegistry()

	server := &MCPServer{
		config:      cfg,
		logger:      logger,
		registry:    registry,
		rbac:        rbac,
		auditLogger: auditLogger,
		executor:    executor,
	}

	// 注册所有工具
	tools.RegisterQueryTools(registry, executor)
	tools.RegisterSchemaTools(registry, executor)
	tools.RegisterMonitorTools(registry, executor)

	logger.Info("MCP Server初始化完成", zap.Int("tools", registry.Count()))

	return server, nil
}

// Start 启动服务
func (s *MCPServer) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	s.logger.Info("启动MCP Server", zap.String("addr", addr))

	http.HandleFunc("/mcp", s.handleMCP)
	http.HandleFunc("/health", s.handleHealth)

	return http.ListenAndServe(addr, nil)
}

func (s *MCPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *MCPServer) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 获取Token
	token := r.Header.Get("Authorization")
	if token == "" {
		token = r.URL.Query().Get("token")
	}

	clientIP := r.RemoteAddr

	var req api.MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := api.MCPResponse{
			JSONRPC: "2.0",
			Error: &api.MCPError{
				Code:    api.ErrCodeParseError,
				Message: "解析请求失败",
			},
			ID: req.ID,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := s.handleRequest(r.Context(), &req, token, clientIP)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *MCPServer) handleRequest(ctx context.Context, req *api.MCPRequest, token, clientIP string) *api.MCPResponse {
	// 认证
	if s.config.Auth.Enabled && token != "" {
		role, ok := s.rbac.GetRole(token)
		if !ok {
			return &api.MCPResponse{
				JSONRPC: "2.0",
				Error: &api.MCPError{
					Code:    api.ErrCodeUnauthorized,
					Message: "认证失败",
				},
				ID: req.ID,
			}
		}
		ctx = auth.ContextWithRole(ctx, role)
	}

	// 添加请求上下文
	requestID := uuid.New().String()
	ctx = context.WithValue(ctx, "request_id", requestID)
	ctx = context.WithValue(ctx, "token", token)
	ctx = context.WithValue(ctx, "client_ip", clientIP)

	// 路由请求
	switch req.Method {
	case api.MethodInitialize:
		return s.handleInitialize(ctx, req)
	case api.MethodListTools:
		return s.handleListTools(ctx, req)
	case api.MethodCallTool:
		return s.handleCallTool(ctx, req)
	default:
		return &api.MCPResponse{
			JSONRPC: "2.0",
			Error: &api.MCPError{
				Code:    api.ErrCodeMethodNotFound,
				Message: fmt.Sprintf("未知方法: %s", req.Method),
			},
			ID: req.ID,
		}
	}
}

func (s *MCPServer) handleInitialize(ctx context.Context, req *api.MCPRequest) *api.MCPResponse {
	return &api.MCPResponse{
		JSONRPC: "2.0",
		Result: map[string]interface{}{
			"protocolVersion": "0.1.0",
			"serverInfo": map[string]string{
				"name":    "MySQL MCP Server",
				"version": "1.0.0",
			},
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
		},
		ID: req.ID,
	}
}

func (s *MCPServer) handleListTools(ctx context.Context, req *api.MCPRequest) *api.MCPResponse {
	allTools := s.registry.List()

	// 根据权限过滤工具
	var availableTools []api.Tool
	role, hasRole := auth.RoleFromContext(ctx)

	for _, tool := range allTools {
		if !hasRole || !s.config.Auth.Enabled || s.rbac.CanAccessTool(role, tool.Name) {
			availableTools = append(availableTools, tool)
		}
	}

	return &api.MCPResponse{
		JSONRPC: "2.0",
		Result: map[string]interface{}{
			"tools": availableTools,
		},
		ID: req.ID,
	}
}

func (s *MCPServer) handleCallTool(ctx context.Context, req *api.MCPRequest) *api.MCPResponse {
	var params api.CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &api.MCPResponse{
			JSONRPC: "2.0",
			Error: &api.MCPError{
				Code:    api.ErrCodeInvalidParams,
				Message: "解析参数失败",
			},
			ID: req.ID,
		}
	}

	// 检查权限
	if s.config.Auth.Enabled {
		role, hasRole := auth.RoleFromContext(ctx)
		if hasRole && !s.rbac.CanAccessTool(role, params.Name) {
			return &api.MCPResponse{
				JSONRPC: "2.0",
				Error: &api.MCPError{
					Code:    api.ErrCodeForbidden,
					Message: fmt.Sprintf("没有权限调用工具: %s", params.Name),
				},
				ID: req.ID,
			}
		}
	}

	// 获取工具
	tool, ok := s.registry.Get(params.Name)
	if !ok {
		return &api.MCPResponse{
			JSONRPC: "2.0",
			Error: &api.MCPError{
				Code:    api.ErrCodeMethodNotFound,
				Message: fmt.Sprintf("工具不存在: %s", params.Name),
			},
			ID: req.ID,
		}
	}

	// 添加工具名到上下文
	ctx = context.WithValue(ctx, "tool_name", params.Name)

	// 执行工具
	result, err := tool.Handler(ctx, params.Arguments)
	if err != nil {
		return &api.MCPResponse{
			JSONRPC: "2.0",
			Error: &api.MCPError{
				Code:    api.ErrCodeInternalError,
				Message: err.Error(),
			},
			ID: req.ID,
		}
	}

	return &api.MCPResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      req.ID,
	}
}

// Close 关闭服务器
func (s *MCPServer) Close() error {
	if s.auditLogger != nil {
		s.auditLogger.Close()
	}
	return s.executor.Close()
}

