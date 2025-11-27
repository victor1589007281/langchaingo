#!/bin/bash
# MySQL DB Agent 安装脚本

set -e

echo "==================================="
echo "MySQL DB Agent 安装脚本"
echo "==================================="

# 检查Go
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go 1.21+"
    exit 1
fi
echo "✅ Go 已安装: $(go version)"

# 检查Ollama
if ! command -v ollama &> /dev/null; then
    echo "📦 安装 Ollama..."
    curl -fsSL https://ollama.com/install.sh | sh
else
    echo "✅ Ollama 已安装"
fi

# 启动Ollama服务
if ! curl -s http://localhost:11434/api/tags > /dev/null 2>&1; then
    echo "🚀 启动 Ollama 服务..."
    ollama serve &
    sleep 3
fi
echo "✅ Ollama 服务运行中"

# 下载模型
echo "📦 下载 Qwen2.5 模型..."
ollama pull qwen2.5:7b-instruct

echo "📦 下载嵌入模型..."
ollama pull nomic-embed-text

# 安装Go依赖
echo "📦 安装 Go 依赖..."
go mod tidy

# 创建目录
mkdir -p logs data

echo ""
echo "==================================="
echo "✅ 安装完成！"
echo "==================================="
echo ""
echo "使用方法:"
echo "  1. 配置 MySQL 连接: vim configs/mcp-server.yaml"
echo "  2. 启动 MCP Server:  make run-mcp"
echo "  3. 启动 Agent:       make run-agent"
echo ""
echo "或者一键启动: make run-all"
echo ""

