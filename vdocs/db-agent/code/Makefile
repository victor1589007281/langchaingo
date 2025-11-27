# MySQL DB Agent Makefile

.PHONY: all build run-mcp run-agent run-all clean test

# 默认目标
all: build

# 构建所有程序
build:
	@echo "构建 MCP Server..."
	go build -o bin/mcp-server ./cmd/mcp-server
	@echo "构建 Agent..."
	go build -o bin/agent ./cmd/agent
	@echo "构建完成"

# 运行 MCP Server
run-mcp:
	@echo "启动 MCP Server..."
	go run ./cmd/mcp-server -config configs/mcp-server.yaml

# 运行 Agent
run-agent:
	@echo "启动 Agent..."
	go run ./cmd/agent -config configs/agent.yaml

# 同时运行所有服务
run-all:
	@echo "启动所有服务..."
	@mkdir -p logs
	go run ./cmd/mcp-server -config configs/mcp-server.yaml &
	@sleep 2
	go run ./cmd/agent -config configs/agent.yaml

# 清理
clean:
	rm -rf bin/
	rm -rf logs/

# 测试
test:
	go test -v ./...

# 安装依赖
deps:
	go mod tidy
	go mod download

# 检查 Ollama
check-ollama:
	@echo "检查 Ollama 状态..."
	@curl -s http://localhost:11434/api/tags > /dev/null && echo "✅ Ollama 运行中" || echo "❌ Ollama 未运行，请执行: ollama serve"

# 下载模型
pull-models:
	@echo "下载模型..."
	ollama pull qwen2.5:7b-instruct
	ollama pull nomic-embed-text

# 帮助
help:
	@echo "可用命令:"
	@echo "  make build       - 构建所有程序"
	@echo "  make run-mcp     - 运行 MCP Server"
	@echo "  make run-agent   - 运行 Agent"
	@echo "  make run-all     - 运行所有服务"
	@echo "  make clean       - 清理构建产物"
	@echo "  make test        - 运行测试"
	@echo "  make deps        - 安装依赖"
	@echo "  make check-ollama - 检查 Ollama 状态"
	@echo "  make pull-models - 下载模型"

