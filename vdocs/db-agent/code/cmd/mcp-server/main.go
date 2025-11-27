// MCP Server entry point
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"db-agent/internal/config"
	"db-agent/internal/mcp/server"
)

func main() {
	configPath := flag.String("config", "configs/mcp-server.yaml", "配置文件路径")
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

	// 创建服务器
	srv, err := server.NewMCPServer(cfg, logger)
	if err != nil {
		logger.Fatal("创建MCP Server失败", zap.Error(err))
	}

	// 优雅关闭
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		logger.Info("正在关闭服务...")
		if err := srv.Close(); err != nil {
			logger.Error("关闭服务失败", zap.Error(err))
		}
		os.Exit(0)
	}()

	// 启动服务
	if err := srv.Start(); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}

