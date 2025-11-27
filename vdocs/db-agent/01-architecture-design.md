# MySQL数据库管理智能体 - 整体架构设计

## 1. 项目概述

构建一个基于Go语言的MySQL数据库管理智能体，集成私有知识库、MCP协议服务、本地大模型和智能Agent，实现数据库的智能化管理、查询优化、故障诊断等功能。

## 2. 系统架构

### 2.1 整体架构图

```mermaid
graph TB
    subgraph "**用户交互层**"
        CLI["**CLI客户端**<br/>命令行交互"]
        API["**REST API**<br/>HTTP接口"]
        WEB["**Web UI**<br/>可视化界面"]
    end
    
    subgraph "**智能Agent层**"
        AGENT["**DB Agent**<br/>流程编排<br/>决策引擎"]
        PROMPT["**提示工程**<br/>动态Prompt<br/>Few-shot"]
        MEMORY["**对话记忆**<br/>上下文管理"]
    end
    
    subgraph "**MCP协议层**"
        MCP["**MCP Server**<br/>Model Context Protocol"]
        AUTH["**权限控制**<br/>RBAC"]
        AUDIT["**审计日志**<br/>操作记录"]
    end
    
    subgraph "**工具层**"
        TOOLS["**数据库工具**<br/>CRUD/DDL/DML"]
        ANALYZE["**分析工具**<br/>执行计划/索引建议"]
        MONITOR["**监控工具**<br/>性能指标/慢查询"]
    end
    
    subgraph "**知识库层**"
        RAG["**RAG引擎**<br/>检索增强生成"]
        VECTOR["**向量存储**<br/>ChromaDB/Milvus"]
        DOCS["**文档库**<br/>MySQL文档+源码"]
    end
    
    subgraph "**大模型层**"
        LLM["**本地LLM**<br/>Ollama/llama.cpp"]
        EMBED["**嵌入模型**<br/>本地Embedding"]
    end
    
    subgraph "**数据层**"
        MYSQL["**MySQL实例**<br/>目标数据库"]
        META["**元数据库**<br/>配置/日志"]
    end
    
    CLI --> AGENT
    API --> AGENT
    WEB --> AGENT
    
    AGENT --> PROMPT
    AGENT --> MEMORY
    AGENT --> MCP
    AGENT --> RAG
    
    MCP --> AUTH
    MCP --> AUDIT
    MCP --> TOOLS
    MCP --> ANALYZE
    MCP --> MONITOR
    
    RAG --> VECTOR
    RAG --> DOCS
    RAG --> LLM
    RAG --> EMBED
    
    TOOLS --> MYSQL
    ANALYZE --> MYSQL
    MONITOR --> MYSQL
    AUDIT --> META
    
    style AGENT fill:#ffcdd2,stroke:#b71c1c,stroke-width:3px
    style MCP fill:#e3f2fd,stroke:#1565c0,stroke-width:3px
    style RAG fill:#e8f5e9,stroke:#2e7d32,stroke-width:3px
    style LLM fill:#fff3e0,stroke:#e65100,stroke-width:3px
```

### 2.2 技术栈选型

| 层级 | 技术选择 | 说明 |
|------|---------|------|
| **编程语言** | Go 1.21+ | 高性能、并发友好 |
| **Agent框架** | LangChainGo | 成熟的Go LLM框架 |
| **本地LLM** | Ollama + Qwen2.5/DeepSeek | 小型主机友好，中文支持好 |
| **嵌入模型** | bge-m3 / nomic-embed-text | 多语言、本地运行 |
| **向量数据库** | ChromaDB / SQLite+向量扩展 | 轻量级，易部署 |
| **MCP协议** | 自实现 Go Server | 标准MCP协议 |
| **数据库驱动** | go-sql-driver/mysql | 官方MySQL驱动 |
| **Web框架** | Gin / Echo | 高性能HTTP服务 |
| **配置管理** | Viper | 配置文件管理 |
| **日志** | Zap | 高性能日志 |

### 2.3 核心模块划分

```
db-agent/
├── cmd/                    # 入口程序
│   ├── agent/              # Agent主程序
│   ├── mcp-server/         # MCP Server
│   └── knowledge-builder/  # 知识库构建工具
├── internal/
│   ├── agent/              # Agent核心逻辑
│   │   ├── planner/        # 任务规划
│   │   ├── executor/       # 执行器
│   │   └── memory/         # 记忆管理
│   ├── mcp/                # MCP协议实现
│   │   ├── server/         # MCP Server
│   │   ├── tools/          # 工具定义
│   │   ├── auth/           # 权限控制
│   │   └── audit/          # 审计日志
│   ├── knowledge/          # 知识库
│   │   ├── loader/         # 文档加载
│   │   ├── splitter/       # 文本分割
│   │   ├── embedder/       # 向量嵌入
│   │   └── retriever/      # 检索器
│   ├── llm/                # LLM适配
│   │   ├── ollama/         # Ollama适配
│   │   └── prompts/        # Prompt模板
│   └── mysql/              # MySQL操作
│       ├── executor/       # SQL执行
│       ├── analyzer/       # SQL分析
│       └── monitor/        # 监控
├── configs/                # 配置文件
├── scripts/                # 构建脚本
└── docs/                   # 文档
```

## 3. 数据流架构

### 3.1 查询处理流程

```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Agent** as **DB Agent**
    participant **RAG** as **知识库**
    participant **LLM** as **本地LLM**
    participant **MCP** as **MCP Server**
    participant **MySQL** as **MySQL**
    
    **User**->>**Agent**: 自然语言问题<br/>"查询慢怎么优化？"
    
    activate **Agent**
    
    **Agent**->>**Agent**: 意图识别<br/>分类问题类型
    
    alt 需要知识检索
        **Agent**->>**RAG**: 检索相关文档
        **RAG**->>**LLM**: 向量化查询
        **RAG**-->>**Agent**: 相关文档片段
    end
    
    **Agent**->>**LLM**: 生成执行计划<br/>（带上下文）
    **LLM**-->>**Agent**: 工具调用决策
    
    loop 执行工具链
        **Agent**->>**MCP**: 调用工具<br/>（如EXPLAIN）
        **MCP**->>**MySQL**: 执行SQL
        **MySQL**-->>**MCP**: 返回结果
        **MCP**-->>**Agent**: 工具结果
    end
    
    **Agent**->>**LLM**: 综合分析<br/>生成建议
    **LLM**-->>**Agent**: 最终答案
    
    **Agent**-->>**User**: 优化建议+SQL
    deactivate **Agent**
```

### 3.2 权限控制流程

```mermaid
graph LR
    subgraph "**认证流程**"
        REQ["**请求**"] --> AUTH["**认证**<br/>Token验证"]
        AUTH --> RBAC["**RBAC**<br/>角色检查"]
        RBAC --> PERM["**权限**<br/>操作权限"]
    end
    
    subgraph "**角色定义**"
        ADMIN["**admin**<br/>全部权限"]
        DBA["**dba**<br/>DDL+DML"]
        DEV["**developer**<br/>只读+DML"]
        READONLY["**readonly**<br/>只读"]
    end
    
    subgraph "**操作类型**"
        READ["**读操作**<br/>SELECT"]
        WRITE["**写操作**<br/>INSERT/UPDATE/DELETE"]
        DDL["**DDL操作**<br/>CREATE/ALTER/DROP"]
        ADMIN_OP["**管理操作**<br/>用户/权限管理"]
    end
    
    PERM --> READ
    PERM --> WRITE
    PERM --> DDL
    PERM --> ADMIN_OP
    
    ADMIN --> ADMIN_OP
    DBA --> DDL
    DBA --> WRITE
    DEV --> WRITE
    READONLY --> READ
    
    style AUTH fill:#ffcdd2,stroke:#b71c1c,stroke-width:2px
    style RBAC fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
```

## 4. 部署架构

### 4.1 小型主机部署方案

```mermaid
graph TB
    subgraph "**单机部署 - 推荐16GB以上RAM**"
        subgraph "**容器组**"
            OLLAMA["**Ollama**<br/>Qwen2.5-7B-Instruct<br/>约8GB显存或内存"]
            CHROMA["**ChromaDB**<br/>向量存储<br/>约1GB"]
            AGENT_SVC["**Agent服务**<br/>Go程序<br/>约500MB"]
            MCP_SVC["**MCP Server**<br/>Go程序<br/>约200MB"]
        end
        
        subgraph "**存储**"
            DATA["**数据卷**<br/>知识库数据"]
            LOGS["**日志卷**<br/>审计日志"]
        end
    end
    
    subgraph "**外部**"
        MYSQL["**MySQL实例**<br/>目标数据库"]
    end
    
    OLLAMA --> AGENT_SVC
    CHROMA --> AGENT_SVC
    AGENT_SVC --> MCP_SVC
    MCP_SVC --> MYSQL
    AGENT_SVC --> DATA
    MCP_SVC --> LOGS
    
    style OLLAMA fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style AGENT_SVC fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
```

### 4.2 资源需求

| 组件 | CPU | 内存 | 存储 | GPU（可选） |
|------|-----|------|------|-------------|
| **Ollama (Qwen2.5-7B)** | 4核 | 8GB | 10GB | 8GB VRAM |
| **ChromaDB** | 1核 | 1GB | 5GB+ | - |
| **Agent服务** | 2核 | 512MB | 100MB | - |
| **MCP Server** | 1核 | 256MB | 100MB | - |
| **知识库数据** | - | - | 10GB+ | - |
| **总计（推荐）** | **8核** | **16GB** | **30GB** | **可选** |

**无GPU方案**：使用CPU推理，Qwen2.5-7B约需16GB内存，推理速度约10-20 tokens/s

## 5. 安全设计

### 5.1 安全架构

```mermaid
graph TB
    subgraph "**安全层次**"
        L1["**网络层**<br/>TLS/mTLS<br/>IP白名单"]
        L2["**认证层**<br/>JWT Token<br/>API Key"]
        L3["**授权层**<br/>RBAC<br/>细粒度权限"]
        L4["**审计层**<br/>操作日志<br/>敏感数据脱敏"]
        L5["**执行层**<br/>SQL注入防护<br/>危险操作拦截"]
    end
    
    L1 --> L2 --> L3 --> L4 --> L5
    
    style L1 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style L3 fill:#ffcdd2,stroke:#b71c1c,stroke-width:2px
    style L4 fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
```

### 5.2 危险操作控制

| 操作类型 | 风险等级 | 控制策略 |
|---------|---------|---------|
| `DROP DATABASE/TABLE` | 🔴 高 | 禁止/需二次确认 |
| `TRUNCATE TABLE` | 🔴 高 | 禁止/需二次确认 |
| `DELETE` 无WHERE | 🔴 高 | 自动拦截 |
| `UPDATE` 无WHERE | 🟠 中 | 警告+确认 |
| `ALTER TABLE` | 🟠 中 | 需DBA权限 |
| `SELECT *` 大表 | 🟡 低 | 自动加LIMIT |

## 6. 技术选型详情

### 6.1 本地大模型选型

| 模型 | 参数量 | 内存需求 | 中文能力 | 推荐场景 |
|------|--------|---------|---------|---------|
| **Qwen2.5-7B-Instruct** | 7B | 8GB | ⭐⭐⭐⭐⭐ | **推荐首选** |
| **DeepSeek-Coder-6.7B** | 6.7B | 7GB | ⭐⭐⭐⭐ | 代码/SQL场景 |
| **CodeLlama-7B** | 7B | 8GB | ⭐⭐ | 纯代码场景 |
| **Llama3.2-3B** | 3B | 4GB | ⭐⭐ | 资源受限 |
| **Qwen2.5-3B** | 3B | 4GB | ⭐⭐⭐⭐ | 资源受限+中文 |

**推荐**：Qwen2.5-7B-Instruct（中文好、指令遵循强）

### 6.2 嵌入模型选型

| 模型 | 维度 | 大小 | 多语言 | 推荐 |
|------|------|------|--------|------|
| **bge-m3** | 1024 | 2GB | ✅ | **首选** |
| **nomic-embed-text** | 768 | 500MB | ✅ | 轻量 |
| **bge-large-zh** | 1024 | 1.3GB | 中文 | 纯中文 |

### 6.3 向量数据库选型

| 数据库 | 部署复杂度 | 性能 | 推荐场景 |
|--------|-----------|------|---------|
| **ChromaDB** | 简单 | 中 | **开发/小规模** |
| **SQLite+向量** | 简单 | 中 | 嵌入式 |
| **Milvus** | 中等 | 高 | 大规模 |
| **Qdrant** | 中等 | 高 | 生产环境 |

## 7. 智能体能力范围

### 7.1 可解决的数据库问题

| 问题类型 | 能力级别 | 具体功能 |
|---------|---------|---------|
| **SQL查询优化** | ⭐⭐⭐⭐⭐ | EXPLAIN分析、索引建议、SQL重写 |
| **慢查询诊断** | ⭐⭐⭐⭐⭐ | 慢日志分析、瓶颈定位 |
| **索引管理** | ⭐⭐⭐⭐ | 索引使用分析、冗余检测、创建建议 |
| **表结构分析** | ⭐⭐⭐⭐ | 表设计审查、规范检查 |
| **性能监控** | ⭐⭐⭐⭐ | 实时指标、趋势分析 |
| **死锁分析** | ⭐⭐⭐ | 死锁检测、原因分析 |
| **备份恢复** | ⭐⭐⭐ | 备份建议、恢复指导 |
| **主从复制** | ⭐⭐⭐ | 状态检查、延迟分析 |
| **参数调优** | ⭐⭐⭐ | 参数建议（基于知识库） |
| **故障诊断** | ⭐⭐⭐ | 错误分析、解决方案 |

## 8. 下一步

1. **知识库构建** - 实现MySQL文档和源码的索引
2. **MCP Server** - 实现数据库操作工具
3. **Agent实现** - 实现智能决策和流程编排
4. **集成测试** - 端到端测试

---

*文档版本: v1.0*
*更新日期: 2024-11*
