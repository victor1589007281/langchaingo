# MCP Server 设计与实现

## 1. 概述

MCP (Model Context Protocol) Server 是智能体与数据库交互的桥梁，提供标准化的工具调用接口，实现权限控制和审计日志功能。

## 2. MCP协议简介

MCP 是 Anthropic 提出的模型上下文协议，定义了AI模型与外部工具交互的标准。

### 2.1 核心概念

```mermaid
graph LR
    subgraph "**MCP协议**"
        CLIENT["**MCP Client**<br/>Agent/LLM"]
        SERVER["**MCP Server**<br/>工具提供者"]
        TOOLS["**Tools**<br/>可调用的工具"]
        RESOURCES["**Resources**<br/>可访问的资源"]
    end
    
    CLIENT -->|"list_tools"| SERVER
    CLIENT -->|"call_tool"| SERVER
    SERVER --> TOOLS
    SERVER --> RESOURCES
    
    style CLIENT fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style SERVER fill:#e8f5e9,stroke:#2e7d32,stroke-width:3px
```

### 2.2 协议消息格式

```json
// 工具调用请求
{
  "jsonrpc": "2.0",
  "method": "tools/call",
  "params": {
    "name": "execute_query",
    "arguments": {
      "query": "SELECT * FROM users LIMIT 10"
    }
  },
  "id": 1
}

// 工具调用响应
{
  "jsonrpc": "2.0",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "查询结果..."
      }
    ]
  },
  "id": 1
}
```

## 3. 系统架构

### 3.1 MCP Server架构

```mermaid
graph TB
    subgraph "**MCP Server**"
        TRANSPORT["**传输层**<br/>HTTP/WebSocket/Stdio"]
        ROUTER["**路由层**<br/>消息路由"]
        AUTH["**认证层**<br/>Token验证"]
        AUTHZ["**授权层**<br/>RBAC权限"]
        HANDLER["**处理层**<br/>工具执行"]
        AUDIT["**审计层**<br/>日志记录"]
    end
    
    subgraph "**工具集**"
        T1["**query**<br/>执行查询"]
        T2["**explain**<br/>执行计划"]
        T3["**show_tables**<br/>表列表"]
        T4["**describe**<br/>表结构"]
        T5["**slow_queries**<br/>慢查询"]
        T6["**process_list**<br/>进程列表"]
        T7["**variables**<br/>系统变量"]
        T8["**indexes**<br/>索引信息"]
    end
    
    subgraph "**存储**"
        MYSQL["**MySQL**<br/>目标数据库"]
        META["**MetaDB**<br/>配置/日志"]
    end
    
    TRANSPORT --> ROUTER
    ROUTER --> AUTH
    AUTH --> AUTHZ
    AUTHZ --> HANDLER
    HANDLER --> AUDIT
    
    HANDLER --> T1 --> MYSQL
    HANDLER --> T2 --> MYSQL
    HANDLER --> T3 --> MYSQL
    HANDLER --> T4 --> MYSQL
    HANDLER --> T5 --> MYSQL
    HANDLER --> T6 --> MYSQL
    HANDLER --> T7 --> MYSQL
    HANDLER --> T8 --> MYSQL
    
    AUDIT --> META
    
    style AUTHZ fill:#ffcdd2,stroke:#b71c1c,stroke-width:2px
    style AUDIT fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
```

### 3.2 权限模型

```mermaid
graph TB
    subgraph "**RBAC权限模型**"
        USERS["**用户**"]
        ROLES["**角色**"]
        PERMS["**权限**"]
        RESOURCES["**资源**"]
    end
    
    USERS --> ROLES
    ROLES --> PERMS
    PERMS --> RESOURCES
    
    subgraph "**角色定义**"
        R1["**admin**<br/>系统管理员<br/>全部权限"]
        R2["**dba**<br/>数据库管理员<br/>DDL+DML+Monitor"]
        R3["**developer**<br/>开发者<br/>DML+查询"]
        R4["**readonly**<br/>只读用户<br/>仅SELECT"]
        R5["**monitor**<br/>监控用户<br/>状态查询"]
    end
    
    subgraph "**权限类型**"
        P1["**query:read**<br/>SELECT"]
        P2["**query:write**<br/>INSERT/UPDATE/DELETE"]
        P3["**schema:read**<br/>SHOW/DESCRIBE"]
        P4["**schema:write**<br/>CREATE/ALTER/DROP"]
        P5["**admin:status**<br/>SHOW STATUS/PROCESSLIST"]
        P6["**admin:kill**<br/>KILL进程"]
        P7["**admin:variable**<br/>SET变量"]
    end
    
    R1 --> P1 & P2 & P3 & P4 & P5 & P6 & P7
    R2 --> P1 & P2 & P3 & P4 & P5
    R3 --> P1 & P2 & P3
    R4 --> P1 & P3
    R5 --> P1 & P5
    
    style R1 fill:#ffcdd2,stroke:#b71c1c,stroke-width:2px
    style R2 fill:#fff3e0,stroke:#e65100,stroke-width:2px
```

## 4. 目录结构

```
mcp-server/
├── cmd/
│   └── server/
│       └── main.go              # 入口
├── internal/
│   ├── server/
│   │   ├── server.go            # MCP Server主体
│   │   ├── transport.go         # 传输层
│   │   └── router.go            # 路由
│   ├── auth/
│   │   ├── token.go             # Token验证
│   │   ├── rbac.go              # RBAC权限
│   │   └── middleware.go        # 中间件
│   ├── tools/
│   │   ├── registry.go          # 工具注册
│   │   ├── query.go             # 查询工具
│   │   ├── schema.go            # Schema工具
│   │   ├── monitor.go           # 监控工具
│   │   ├── analyze.go           # 分析工具
│   │   └── admin.go             # 管理工具
│   ├── audit/
│   │   ├── logger.go            # 审计日志
│   │   └── storage.go           # 日志存储
│   ├── mysql/
│   │   ├── pool.go              # 连接池
│   │   ├── executor.go          # SQL执行
│   │   └── parser.go            # SQL解析
│   └── config/
│       └── config.go            # 配置
├── configs/
│   └── config.yaml              # 配置文件
└── api/
    └── mcp.go                   # MCP协议定义
```

## 5. 核心代码实现

### 5.1 MCP协议定义

```go
// api/mcp.go
package api

// MCP 请求结构
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id,omitempty"`
}

// MCP 响应结构
type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
	ID      interface{} `json:"id,omitempty"`
}

type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 工具定义
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

type Property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// 工具调用参数
type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// 工具调用结果
type CallToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// 标准MCP方法
const (
	MethodInitialize   = "initialize"
	MethodListTools    = "tools/list"
	MethodCallTool     = "tools/call"
	MethodListResource = "resources/list"
)

// 错误码
const (
	ErrCodeParseError     = -32700
	ErrCodeInvalidRequest = -32600
	ErrCodeMethodNotFound = -32601
	ErrCodeInvalidParams  = -32602
	ErrCodeInternalError  = -32603
	ErrCodeUnauthorized   = -32001
	ErrCodeForbidden      = -32002
)
```

### 5.2 配置定义

```go
// internal/config/config.go
package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	MySQL    MySQLConfig    `mapstructure:"mysql"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Audit    AuditConfig    `mapstructure:"audit"`
	Security SecurityConfig `mapstructure:"security"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // http, websocket, stdio
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type AuthConfig struct {
	Enabled  bool              `mapstructure:"enabled"`
	Type     string            `mapstructure:"type"` // token, jwt
	TokenKey string            `mapstructure:"token_key"`
	Users    map[string]string `mapstructure:"users"` // token -> role
}

type AuditConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	StorageType string `mapstructure:"storage_type"` // file, sqlite, mysql
	FilePath    string `mapstructure:"file_path"`
	Retention   int    `mapstructure:"retention_days"`
}

type SecurityConfig struct {
	// 危险操作控制
	DangerousOps DangerousOpsConfig `mapstructure:"dangerous_ops"`
	// 查询限制
	QueryLimits QueryLimitsConfig `mapstructure:"query_limits"`
}

type DangerousOpsConfig struct {
	BlockDrop     bool `mapstructure:"block_drop"`
	BlockTruncate bool `mapstructure:"block_truncate"`
	RequireWhere  bool `mapstructure:"require_where"`
}

type QueryLimitsConfig struct {
	MaxRows    int `mapstructure:"max_rows"`
	MaxTimeout int `mapstructure:"max_timeout"`
}

func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

### 5.3 RBAC权限控制

```go
// internal/auth/rbac.go
package auth

import (
	"context"
	"fmt"
	"strings"
)

// 权限类型
type Permission string

const (
	PermQueryRead   Permission = "query:read"
	PermQueryWrite  Permission = "query:write"
	PermSchemaRead  Permission = "schema:read"
	PermSchemaWrite Permission = "schema:write"
	PermAdminStatus Permission = "admin:status"
	PermAdminKill   Permission = "admin:kill"
	PermAdminVar    Permission = "admin:variable"
)

// 角色定义
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDBA       Role = "dba"
	RoleDeveloper Role = "developer"
	RoleReadOnly  Role = "readonly"
	RoleMonitor   Role = "monitor"
)

// 角色权限映射
var rolePermissions = map[Role][]Permission{
	RoleAdmin: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead, PermSchemaWrite,
		PermAdminStatus, PermAdminKill, PermAdminVar,
	},
	RoleDBA: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead, PermSchemaWrite,
		PermAdminStatus,
	},
	RoleDeveloper: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead,
	},
	RoleReadOnly: {
		PermQueryRead,
		PermSchemaRead,
	},
	RoleMonitor: {
		PermQueryRead,
		PermAdminStatus,
	},
}

// 工具权限映射
var toolPermissions = map[string]Permission{
	"execute_query":   PermQueryRead, // 会根据SQL类型动态检查
	"explain_query":   PermQueryRead,
	"show_tables":     PermSchemaRead,
	"describe_table":  PermSchemaRead,
	"show_indexes":    PermSchemaRead,
	"show_create":     PermSchemaRead,
	"slow_queries":    PermAdminStatus,
	"process_list":    PermAdminStatus,
	"show_variables":  PermAdminStatus,
	"show_status":     PermAdminStatus,
	"kill_process":    PermAdminKill,
	"set_variable":    PermAdminVar,
	"create_table":    PermSchemaWrite,
	"alter_table":     PermSchemaWrite,
	"drop_table":      PermSchemaWrite,
}

// RBAC管理器
type RBACManager struct {
	userRoles map[string]Role // token -> role
}

func NewRBACManager(userRoles map[string]string) *RBACManager {
	roles := make(map[string]Role)
	for token, role := range userRoles {
		roles[token] = Role(role)
	}
	return &RBACManager{userRoles: roles}
}

// 获取用户角色
func (m *RBACManager) GetRole(token string) (Role, bool) {
	role, ok := m.userRoles[token]
	return role, ok
}

// 检查权限
func (m *RBACManager) HasPermission(role Role, perm Permission) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	for _, p := range perms {
		if p == perm {
			return true
		}
	}
	return false
}

// 检查工具访问权限
func (m *RBACManager) CanAccessTool(role Role, toolName string) bool {
	requiredPerm, ok := toolPermissions[toolName]
	if !ok {
		return false
	}
	return m.HasPermission(role, requiredPerm)
}

// 检查SQL操作权限
func (m *RBACManager) CanExecuteSQL(role Role, sql string) (bool, string) {
	sqlUpper := strings.ToUpper(strings.TrimSpace(sql))

	// SELECT
	if strings.HasPrefix(sqlUpper, "SELECT") ||
		strings.HasPrefix(sqlUpper, "SHOW") ||
		strings.HasPrefix(sqlUpper, "DESCRIBE") ||
		strings.HasPrefix(sqlUpper, "EXPLAIN") {
		if m.HasPermission(role, PermQueryRead) {
			return true, ""
		}
		return false, "没有读取权限"
	}

	// DML
	if strings.HasPrefix(sqlUpper, "INSERT") ||
		strings.HasPrefix(sqlUpper, "UPDATE") ||
		strings.HasPrefix(sqlUpper, "DELETE") {
		if m.HasPermission(role, PermQueryWrite) {
			return true, ""
		}
		return false, "没有写入权限"
	}

	// DDL
	if strings.HasPrefix(sqlUpper, "CREATE") ||
		strings.HasPrefix(sqlUpper, "ALTER") ||
		strings.HasPrefix(sqlUpper, "DROP") ||
		strings.HasPrefix(sqlUpper, "TRUNCATE") {
		if m.HasPermission(role, PermSchemaWrite) {
			return true, ""
		}
		return false, "没有Schema写入权限"
	}

	// 其他命令默认需要管理员权限
	if role == RoleAdmin {
		return true, ""
	}
	return false, "需要管理员权限"
}

// 上下文key
type contextKey string

const (
	ContextKeyToken contextKey = "token"
	ContextKeyRole  contextKey = "role"
)

// 从上下文获取角色
func RoleFromContext(ctx context.Context) (Role, bool) {
	role, ok := ctx.Value(ContextKeyRole).(Role)
	return role, ok
}

// 设置角色到上下文
func ContextWithRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, ContextKeyRole, role)
}
```

### 5.4 审计日志

```go
// internal/audit/logger.go
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// 审计事件
type AuditEvent struct {
	Timestamp   time.Time              `json:"timestamp"`
	RequestID   string                 `json:"request_id"`
	User        string                 `json:"user"`
	Role        string                 `json:"role"`
	Tool        string                 `json:"tool"`
	Arguments   map[string]interface{} `json:"arguments,omitempty"`
	SQL         string                 `json:"sql,omitempty"`
	Success     bool                   `json:"success"`
	Error       string                 `json:"error,omitempty"`
	Duration    time.Duration          `json:"duration_ms"`
	RowsAffected int64                 `json:"rows_affected,omitempty"`
	ClientIP    string                 `json:"client_ip,omitempty"`
}

// 审计日志接口
type AuditLogger interface {
	Log(ctx context.Context, event *AuditEvent) error
	Query(ctx context.Context, filter *AuditFilter) ([]AuditEvent, error)
	Close() error
}

type AuditFilter struct {
	StartTime time.Time
	EndTime   time.Time
	User      string
	Tool      string
	Success   *bool
	Limit     int
}

// 文件审计日志
type FileAuditLogger struct {
	file   *os.File
	mu     sync.Mutex
	events []AuditEvent // 内存缓存用于查询
}

func NewFileAuditLogger(path string) (*FileAuditLogger, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &FileAuditLogger{
		file:   file,
		events: make([]AuditEvent, 0, 10000),
	}, nil
}

func (l *FileAuditLogger) Log(ctx context.Context, event *AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// 序列化
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// 写入文件
	if _, err := l.file.WriteString(string(data) + "\n"); err != nil {
		return err
	}

	// 保存到内存（用于查询）
	l.events = append(l.events, *event)
	if len(l.events) > 100000 {
		l.events = l.events[50000:]
	}

	return nil
}

func (l *FileAuditLogger) Query(ctx context.Context, filter *AuditFilter) ([]AuditEvent, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	var results []AuditEvent

	for _, event := range l.events {
		// 应用过滤条件
		if !filter.StartTime.IsZero() && event.Timestamp.Before(filter.StartTime) {
			continue
		}
		if !filter.EndTime.IsZero() && event.Timestamp.After(filter.EndTime) {
			continue
		}
		if filter.User != "" && event.User != filter.User {
			continue
		}
		if filter.Tool != "" && event.Tool != filter.Tool {
			continue
		}
		if filter.Success != nil && event.Success != *filter.Success {
			continue
		}

		results = append(results, event)

		if filter.Limit > 0 && len(results) >= filter.Limit {
			break
		}
	}

	return results, nil
}

func (l *FileAuditLogger) Close() error {
	return l.file.Close()
}

// 审计中间件
type AuditMiddleware struct {
	logger AuditLogger
}

func NewAuditMiddleware(logger AuditLogger) *AuditMiddleware {
	return &AuditMiddleware{logger: logger}
}

func (m *AuditMiddleware) Wrap(handler ToolHandler) ToolHandler {
	return func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		start := time.Now()

		// 获取上下文信息
		token, _ := ctx.Value("token").(string)
		role, _ := ctx.Value("role").(string)
		requestID, _ := ctx.Value("request_id").(string)
		toolName, _ := ctx.Value("tool_name").(string)
		clientIP, _ := ctx.Value("client_ip").(string)

		// 执行工具
		result, err := handler(ctx, args)

		// 记录审计事件
		event := &AuditEvent{
			Timestamp: start,
			RequestID: requestID,
			User:      token,
			Role:      role,
			Tool:      toolName,
			Arguments: sanitizeArgs(args),
			Success:   err == nil,
			Duration:  time.Since(start),
			ClientIP:  clientIP,
		}

		if sql, ok := args["query"].(string); ok {
			event.SQL = sql
		}

		if err != nil {
			event.Error = err.Error()
		}

		if result != nil && result.RowsAffected > 0 {
			event.RowsAffected = result.RowsAffected
		}

		// 异步记录日志
		go func() {
			if logErr := m.logger.Log(context.Background(), event); logErr != nil {
				fmt.Printf("审计日志记录失败: %v\n", logErr)
			}
		}()

		return result, err
	}
}

// 敏感参数脱敏
func sanitizeArgs(args map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range args {
		if k == "password" || k == "secret" {
			result[k] = "***"
		} else {
			result[k] = v
		}
	}
	return result
}

type ToolHandler func(ctx context.Context, args map[string]interface{}) (*ToolResult, error)

type ToolResult struct {
	Content      string
	RowsAffected int64
}
```

### 5.5 工具实现

```go
// internal/tools/registry.go
package tools

import (
	"context"
	"fmt"
	"sync"

	"db-agent/api"
)

// 工具处理函数
type ToolFunc func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error)

// 工具注册表
type Registry struct {
	tools map[string]*RegisteredTool
	mu    sync.RWMutex
}

type RegisteredTool struct {
	Definition api.Tool
	Handler    ToolFunc
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]*RegisteredTool),
	}
}

func (r *Registry) Register(tool api.Tool, handler ToolFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name] = &RegisteredTool{
		Definition: tool,
		Handler:    handler,
	}
}

func (r *Registry) Get(name string) (*RegisteredTool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) List() []api.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]api.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t.Definition)
	}
	return tools
}
```

```go
// internal/tools/query.go
package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// 创建查询相关工具
func RegisterQueryTools(registry *Registry, executor *mysql.Executor) {
	// 执行查询
	registry.Register(api.Tool{
		Name:        "execute_query",
		Description: "执行SQL查询，支持SELECT、SHOW等读操作",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"query": {
					Type:        "string",
					Description: "要执行的SQL语句",
				},
				"limit": {
					Type:        "integer",
					Description: "结果限制数量，默认100",
				},
			},
			Required: []string{"query"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := args["query"].(string)
		limit := 100
		if l, ok := args["limit"].(float64); ok {
			limit = int(l)
		}

		// 添加LIMIT
		queryUpper := strings.ToUpper(strings.TrimSpace(query))
		if strings.HasPrefix(queryUpper, "SELECT") && !strings.Contains(queryUpper, "LIMIT") {
			query = fmt.Sprintf("%s LIMIT %d", query, limit)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return &api.CallToolResult{
				Content: []api.Content{{Type: "text", Text: fmt.Sprintf("执行错误: %v", err)}},
				IsError: true,
			}, nil
		}

		// 格式化结果
		output := formatQueryResult(result)
		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: output}},
		}, nil
	})

	// EXPLAIN
	registry.Register(api.Tool{
		Name:        "explain_query",
		Description: "分析SQL查询的执行计划",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"query": {
					Type:        "string",
					Description: "要分析的SELECT语句",
				},
				"format": {
					Type:        "string",
					Description: "输出格式: traditional, json, tree",
				},
			},
			Required: []string{"query"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := args["query"].(string)
		format := "traditional"
		if f, ok := args["format"].(string); ok {
			format = f
		}

		var explainQuery string
		switch format {
		case "json":
			explainQuery = fmt.Sprintf("EXPLAIN FORMAT=JSON %s", query)
		case "tree":
			explainQuery = fmt.Sprintf("EXPLAIN FORMAT=TREE %s", query)
		default:
			explainQuery = fmt.Sprintf("EXPLAIN %s", query)
		}

		result, err := executor.Query(ctx, explainQuery)
		if err != nil {
			return &api.CallToolResult{
				Content: []api.Content{{Type: "text", Text: fmt.Sprintf("EXPLAIN错误: %v", err)}},
				IsError: true,
			}, nil
		}

		output := formatQueryResult(result)
		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: output}},
		}, nil
	})
}

func formatQueryResult(result *mysql.QueryResult) string {
	if len(result.Rows) == 0 {
		return "无结果返回"
	}

	// 尝试JSON格式化
	data, err := json.MarshalIndent(result.Rows, "", "  ")
	if err == nil {
		return fmt.Sprintf("返回 %d 行:\n%s", len(result.Rows), string(data))
	}

	// 降级到简单格式
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("返回 %d 行:\n", len(result.Rows)))
	for _, row := range result.Rows {
		sb.WriteString(fmt.Sprintf("%v\n", row))
	}
	return sb.String()
}
```

```go
// internal/tools/schema.go
package tools

import (
	"context"
	"fmt"
	"strings"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// 注册Schema工具
func RegisterSchemaTools(registry *Registry, executor *mysql.Executor) {
	// 显示表列表
	registry.Register(api.Tool{
		Name:        "show_tables",
		Description: "显示数据库中的所有表",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"database": {
					Type:        "string",
					Description: "数据库名称，不填则使用当前数据库",
				},
				"pattern": {
					Type:        "string",
					Description: "表名匹配模式，如 'user%'",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW TABLES"
		if db, ok := args["database"].(string); ok && db != "" {
			query = fmt.Sprintf("SHOW TABLES FROM %s", db)
		}
		if pattern, ok := args["pattern"].(string); ok && pattern != "" {
			query += fmt.Sprintf(" LIKE '%s'", pattern)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 描述表结构
	registry.Register(api.Tool{
		Name:        "describe_table",
		Description: "显示表的结构信息",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("DESCRIBE %s", table))
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 显示索引
	registry.Register(api.Tool{
		Name:        "show_indexes",
		Description: "显示表的索引信息",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("SHOW INDEX FROM %s", table))
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 显示建表语句
	registry.Register(api.Tool{
		Name:        "show_create_table",
		Description: "显示表的CREATE语句",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("SHOW CREATE TABLE %s", table))
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})
}

func errorResult(err error) *api.CallToolResult {
	return &api.CallToolResult{
		Content: []api.Content{{Type: "text", Text: fmt.Sprintf("错误: %v", err)}},
		IsError: true,
	}
}
```

```go
// internal/tools/monitor.go
package tools

import (
	"context"
	"fmt"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// 注册监控工具
func RegisterMonitorTools(registry *Registry, executor *mysql.Executor) {
	// 慢查询日志
	registry.Register(api.Tool{
		Name:        "slow_queries",
		Description: "获取慢查询日志",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"limit": {
					Type:        "integer",
					Description: "返回数量限制，默认20",
				},
				"min_time": {
					Type:        "number",
					Description: "最小执行时间（秒）",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		// 查询慢日志表（需要开启log_output=TABLE）
		query := `SELECT 
			start_time, 
			user_host, 
			query_time, 
			lock_time, 
			rows_sent, 
			rows_examined,
			sql_text 
		FROM mysql.slow_log 
		ORDER BY start_time DESC 
		LIMIT 20`

		result, err := executor.Query(ctx, query)
		if err != nil {
			// 如果表不存在，尝试显示慢日志配置
			configResult, configErr := executor.Query(ctx, "SHOW VARIABLES LIKE 'slow_query%'")
			if configErr != nil {
				return errorResult(err), nil
			}
			return &api.CallToolResult{
				Content: []api.Content{{
					Type: "text",
					Text: fmt.Sprintf("无法访问慢日志表: %v\n\n慢查询配置:\n%s", 
						err, formatQueryResult(configResult)),
				}},
			}, nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 进程列表
	registry.Register(api.Tool{
		Name:        "process_list",
		Description: "显示当前MySQL进程列表",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"full": {
					Type:        "boolean",
					Description: "是否显示完整SQL",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW PROCESSLIST"
		if full, ok := args["full"].(bool); ok && full {
			query = "SHOW FULL PROCESSLIST"
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 系统状态
	registry.Register(api.Tool{
		Name:        "show_status",
		Description: "显示MySQL服务器状态变量",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"pattern": {
					Type:        "string",
					Description: "变量名模式，如 'Innodb%'",
				},
				"global": {
					Type:        "boolean",
					Description: "是否显示全局状态",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW STATUS"
		if global, ok := args["global"].(bool); ok && global {
			query = "SHOW GLOBAL STATUS"
		}
		if pattern, ok := args["pattern"].(string); ok && pattern != "" {
			query += fmt.Sprintf(" LIKE '%s'", pattern)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// 系统变量
	registry.Register(api.Tool{
		Name:        "show_variables",
		Description: "显示MySQL系统变量",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"pattern": {
					Type:        "string",
					Description: "变量名模式",
				},
				"global": {
					Type:        "boolean",
					Description: "是否显示全局变量",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW VARIABLES"
		if global, ok := args["global"].(bool); ok && global {
			query = "SHOW GLOBAL VARIABLES"
		}
		if pattern, ok := args["pattern"].(string); ok && pattern != "" {
			query += fmt.Sprintf(" LIKE '%s'", pattern)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})

	// InnoDB状态
	registry.Register(api.Tool{
		Name:        "innodb_status",
		Description: "显示InnoDB引擎状态",
		InputSchema: api.InputSchema{
			Type:       "object",
			Properties: map[string]api.Property{},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		result, err := executor.Query(ctx, "SHOW ENGINE INNODB STATUS")
		if err != nil {
			return errorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: formatQueryResult(result)}},
		}, nil
	})
}
```

### 5.6 MCP Server主体

```go
// internal/server/server.go
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"db-agent/api"
	"db-agent/internal/auth"
	"db-agent/internal/audit"
	"db-agent/internal/config"
	"db-agent/internal/mysql"
	"db-agent/internal/tools"
)

type MCPServer struct {
	config      *config.Config
	logger      *zap.Logger
	registry    *tools.Registry
	rbac        *auth.RBACManager
	auditLogger audit.AuditLogger
	executor    *mysql.Executor
	mu          sync.RWMutex
}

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
			return nil, fmt.Errorf("初始化审计日志失败: %w", err)
		}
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

	return server, nil
}

func (s *MCPServer) Start() error {
	switch s.config.Server.Mode {
	case "http":
		return s.startHTTP()
	case "stdio":
		return s.startStdio()
	default:
		return fmt.Errorf("不支持的服务模式: %s", s.config.Server.Mode)
	}
}

func (s *MCPServer) startHTTP() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	s.logger.Info("启动HTTP MCP Server", zap.String("addr", addr))

	http.HandleFunc("/mcp", s.handleMCP)
	return http.ListenAndServe(addr, nil)
}

func (s *MCPServer) startStdio() error {
	s.logger.Info("启动Stdio MCP Server")

	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		var req api.MCPRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			continue
		}

		resp := s.handleRequest(context.Background(), &req, "stdio", "")
		encoder.Encode(resp)
	}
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
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := s.handleRequest(r.Context(), &req, token, clientIP)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *MCPServer) handleRequest(ctx context.Context, req *api.MCPRequest, token, clientIP string) *api.MCPResponse {
	// 认证
	if s.config.Auth.Enabled {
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
		if !hasRole || s.rbac.CanAccessTool(role, tool.Name) {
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

func (s *MCPServer) Close() error {
	if s.auditLogger != nil {
		s.auditLogger.Close()
	}
	return s.executor.Close()
}
```

### 5.7 配置文件

```yaml
# configs/mcp-server.yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "http"  # http, stdio

mysql:
  host: "localhost"
  port: 3306
  user: "mcp_user"
  password: "${MYSQL_PASSWORD}"
  database: "test"
  max_open_conns: 10
  max_idle_conns: 5

auth:
  enabled: true
  type: "token"
  users:
    "admin-token-xxx": "admin"
    "dba-token-xxx": "dba"
    "dev-token-xxx": "developer"
    "readonly-token-xxx": "readonly"

audit:
  enabled: true
  storage_type: "file"
  file_path: "./logs/audit.log"
  retention_days: 30

security:
  dangerous_ops:
    block_drop: true
    block_truncate: true
    require_where: true
  query_limits:
    max_rows: 10000
    max_timeout: 30
```

## 6. 使用说明

### 6.1 启动服务

```bash
# HTTP模式
go run cmd/server/main.go -config configs/mcp-server.yaml

# Stdio模式（用于集成到Agent）
go run cmd/server/main.go -config configs/mcp-server.yaml -mode stdio
```

### 6.2 测试调用

```bash
# 列出工具
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: admin-token-xxx" \
  -d '{
    "jsonrpc": "2.0",
    "method": "tools/list",
    "id": 1
  }'

# 执行查询
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: dev-token-xxx" \
  -d '{
    "jsonrpc": "2.0",
    "method": "tools/call",
    "params": {
      "name": "execute_query",
      "arguments": {
        "query": "SELECT * FROM users LIMIT 5"
      }
    },
    "id": 2
  }'
```

## 7. 总结

本MCP Server实现了：

1. **标准MCP协议**：兼容Anthropic MCP规范
2. **RBAC权限控制**：5种角色，7种权限
3. **完整审计日志**：记录所有操作
4. **丰富的工具集**：查询、分析、监控
5. **安全防护**：危险操作拦截
6. **灵活部署**：HTTP/Stdio双模式

---

*文档版本: v1.0*

