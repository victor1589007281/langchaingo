# MySQL数据库管理智能体

一个基于Go语言的MySQL数据库管理智能体，集成私有知识库、MCP协议服务、本地大模型，实现数据库的智能化管理、查询优化、故障诊断等功能。

## 📚 文档导航

| 文档 | 内容 | 状态 |
|------|------|------|
| [01-architecture-design.md](./01-architecture-design.md) | 整体架构设计和技术选型 | ✅ |
| [02-knowledge-base.md](./02-knowledge-base.md) | 私有知识库构建方案 | ✅ |
| [03-mcp-server.md](./03-mcp-server.md) | MCP Server设计与实现 | ✅ |
| [04-llm-and-agent.md](./04-llm-and-agent.md) | 本地大模型与Agent设计 | ✅ |
| [05-capabilities.md](./05-capabilities.md) | 智能体能力范围 | ✅ |

## 🏗️ 系统架构

```mermaid
graph TB
    subgraph "**用户层**"
        CLI["**CLI**"]
        API["**REST API**"]
    end
    
    subgraph "**Agent层**"
        AGENT["**DB Agent**<br/>ReAct模式"]
        RAG["**RAG引擎**"]
    end
    
    subgraph "**服务层**"
        MCP["**MCP Server**<br/>工具服务"]
        LLM["**Ollama**<br/>本地LLM"]
    end
    
    subgraph "**数据层**"
        MYSQL["**MySQL**"]
        VECTOR["**ChromaDB**"]
    end
    
    CLI --> AGENT
    API --> AGENT
    AGENT --> RAG --> VECTOR
    AGENT --> MCP --> MYSQL
    AGENT --> LLM
    
    style AGENT fill:#ffcdd2,stroke:#b71c1c,stroke-width:3px
```

## 🚀 快速开始

### 环境要求

- Go 1.21+
- Ollama
- MySQL 8.0+
- 16GB+ RAM（推荐）

### 安装步骤

```bash
# 1. 克隆项目
cd vdocs/db-agent/code

# 2. 安装依赖
go mod tidy

# 3. 安装Ollama
curl -fsSL https://ollama.com/install.sh | sh

# 4. 下载模型
ollama pull qwen2.5:7b-instruct
ollama pull nomic-embed-text

# 5. 配置
cp configs/config.example.yaml configs/config.yaml
# 编辑配置文件

# 6. 启动服务
make run-all
```

### 使用示例

```bash
# 查询优化
curl -X POST http://localhost:8081/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "SELECT * FROM users WHERE status=1 查询很慢，怎么优化？"
  }'

# 响应
{
  "answer": "根据分析，建议：\n1. 添加索引...\n2. 避免SELECT *...",
  "tools_called": ["describe_table", "explain_query", "show_indexes"]
}
```

## 📦 项目结构

```
db-agent/
├── code/                    # 可执行代码
│   ├── cmd/
│   │   ├── agent/           # Agent服务入口
│   │   ├── mcp-server/      # MCP Server入口
│   │   └── knowledge-builder/ # 知识库构建工具
│   ├── internal/
│   │   ├── agent/           # Agent核心逻辑
│   │   ├── mcp/             # MCP协议实现
│   │   ├── knowledge/       # 知识库模块
│   │   └── mysql/           # MySQL操作
│   ├── configs/             # 配置文件
│   ├── scripts/             # 脚本
│   └── Makefile
├── 01-architecture-design.md
├── 02-knowledge-base.md
├── 03-mcp-server.md
├── 04-llm-and-agent.md
├── 05-capabilities.md
└── README.md
```

## 🔧 技术栈

| 组件 | 技术选择 |
|------|---------|
| 编程语言 | Go 1.21+ |
| Agent框架 | LangChainGo |
| 本地LLM | Ollama + Qwen2.5-7B |
| 嵌入模型 | nomic-embed-text |
| 向量数据库 | ChromaDB |
| Web框架 | Gin |

## ⭐ 核心能力

- **SQL优化** - 执行计划分析、索引建议、查询改写
- **慢查询分析** - 慢日志解析、瓶颈定位
- **索引管理** - 冗余检测、缺失建议
- **性能监控** - 连接数、QPS、缓冲池
- **错误诊断** - 错误解释、解决方案
- **知识问答** - MySQL概念、最佳实践

## 📄 License

MIT License

---

*项目版本: v1.0.0*

