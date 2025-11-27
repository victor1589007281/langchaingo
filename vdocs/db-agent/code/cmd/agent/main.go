// Agent service entry point
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tmc/langchaingo/llms/ollama"
	"go.uber.org/zap"

	"db-agent/internal/agent/react"
	"db-agent/internal/config"
	"db-agent/internal/mcp/client"
)

func main() {
	configPath := flag.String("config", "configs/agent.yaml", "配置文件路径")
	flag.Parse()

	// 初始化日志
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer logger.Sync()

	// 加载配置
	cfg, err := config.LoadWithDefaults(*configPath)
	if err != nil {
		logger.Fatal("加载配置失败", zap.Error(err))
	}

	ctx := context.Background()

	// 初始化LLM
	llm, err := ollama.New(
		ollama.WithModel(cfg.LLM.Model),
		ollama.WithServerURL(cfg.LLM.BaseURL),
	)
	if err != nil {
		logger.Fatal("初始化LLM失败", zap.Error(err))
	}
	logger.Info("LLM初始化完成", zap.String("model", cfg.LLM.Model))

	// 初始化MCP客户端
	mcpClient, err := client.NewMCPClient(cfg.MCP.URL, cfg.MCP.Token)
	if err != nil {
		logger.Fatal("初始化MCP客户端失败", zap.Error(err))
	}
	logger.Info("MCP客户端初始化完成", zap.String("url", cfg.MCP.URL))

	// 创建Agent
	agent := react.NewAgent(&react.Config{
		LLM:       llm,
		MCPClient: mcpClient,
		MaxSteps:  cfg.Agent.MaxSteps,
	})

	// 启动HTTP服务
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 聊天接口
	router.POST("/chat", func(c *gin.Context) {
		var req struct {
			SessionID string `json:"session_id"`
			Message   string `json:"message"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效请求"})
			return
		}

		if req.Message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
			return
		}

		// 执行Agent
		result, err := agent.Run(ctx, req.Message)
		if err != nil {
			logger.Error("Agent执行失败", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"answer":       result.Answer,
			"steps":        result.Steps,
			"tools_called": result.ToolsCalled,
			"confidence":   result.Confidence,
		})
	})

	// 工具列表
	router.GET("/tools", func(c *gin.Context) {
		tools, err := mcpClient.ListTools(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"tools": tools})
	})

	// 启动服务
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		logger.Info("启动Agent服务", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("服务启动失败", zap.Error(err))
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务关闭失败", zap.Error(err))
	}

	logger.Info("服务已关闭")
}

