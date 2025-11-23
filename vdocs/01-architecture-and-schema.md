# LangChainGo 架构与核心Schema模块详解

## 1. 项目概述

LangChainGo 是 LangChain 的 Go 语言实现，是一个用于构建大语言模型（LLM）应用的框架。通过可组合性（Composability）使开发者能够快速构建强大的 AI 驱动应用。

### 核心设计理念

- **模块化设计**：各组件独立且可组合
- **接口驱动**：基于 Go interface 实现多态和扩展性
- **提供商无关**：支持多种 LLM、向量数据库等服务提供商
- **类型安全**：利用 Go 的强类型系统保证代码质量

## 2. 整体架构

### 架构分层图

```mermaid
graph TB
    subgraph "**应用层**"
        APP["**应用程序**<br/>（Agents, Workflows）"]
    end
    
    subgraph "**编排层**"
        CHAINS["**Chains**<br/>链式调用"]
        AGENTS["**Agents**<br/>智能代理"]
        MEMORY["**Memory**<br/>记忆管理"]
    end
    
    subgraph "**核心抽象层**"
        SCHEMA["**Schema**<br/>核心数据结构"]
        CALLBACKS["**Callbacks**<br/>回调机制"]
        PROMPTS["**Prompts**<br/>提示词模板"]
    end
    
    subgraph "**服务接入层**"
        LLMS["**LLMs**<br/>语言模型"]
        EMBEDDINGS["**Embeddings**<br/>向量嵌入"]
        VECTORSTORES["**VectorStores**<br/>向量数据库"]
        TOOLS["**Tools**<br/>外部工具"]
    end
    
    subgraph "**数据处理层**"
        LOADERS["**DocumentLoaders**<br/>文档加载"]
        SPLITTERS["**TextSplitters**<br/>文本分割"]
        PARSERS["**OutputParsers**<br/>输出解析"]
    end
    
    APP --> CHAINS
    APP --> AGENTS
    CHAINS --> MEMORY
    AGENTS --> MEMORY
    CHAINS --> SCHEMA
    AGENTS --> SCHEMA
    MEMORY --> SCHEMA
    CHAINS --> CALLBACKS
    AGENTS --> CALLBACKS
    CHAINS --> PROMPTS
    AGENTS --> PROMPTS
    LLMS --> SCHEMA
    EMBEDDINGS --> SCHEMA
    VECTORSTORES --> SCHEMA
    TOOLS --> SCHEMA
    CHAINS --> LLMS
    AGENTS --> LLMS
    AGENTS --> TOOLS
    EMBEDDINGS --> VECTORSTORES
    LOADERS --> SPLITTERS
    SPLITTERS --> VECTORSTORES
    CHAINS --> PARSERS
    
    style APP fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style CHAINS fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style AGENTS fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style SCHEMA fill:#f3e5f5,stroke:#4a148c,stroke-width:3px
    style LLMS fill:#e8f5e9,stroke:#1b5e20,stroke-width:2px
    style VECTORSTORES fill:#e8f5e9,stroke:#1b5e20,stroke-width:2px
```

## 3. 核心模块架构

### 模块依赖关系图

```mermaid
graph LR
    subgraph "**核心模块**"
        A["**schema**<br/>核心数据结构"]
        B["**callbacks**<br/>回调机制"]
    end
    
    subgraph "**模型层**"
        C["**llms**<br/>语言模型"]
        D["**embeddings**<br/>向量嵌入"]
    end
    
    subgraph "**存储层**"
        E["**vectorstores**<br/>向量存储"]
        F["**memory**<br/>记忆存储"]
    end
    
    subgraph "**编排层**"
        G["**chains**<br/>链式调用"]
        H["**agents**<br/>智能代理"]
    end
    
    subgraph "**工具层**"
        I["**tools**<br/>外部工具"]
        J["**documentloaders**<br/>文档加载"]
        K["**textsplitter**<br/>文本分割"]
    end
    
    subgraph "**辅助层**"
        L["**prompts**<br/>提示词"]
        M["**outputparser**<br/>输出解析"]
    end
    
    C --> A
    D --> A
    E --> A
    E --> D
    F --> A
    G --> A
    G --> B
    G --> C
    G --> F
    H --> A
    H --> B
    H --> C
    H --> I
    H --> F
    I --> A
    J --> A
    K --> A
    L --> A
    M --> A
    
    style A fill:#ffebee,stroke:#c62828,stroke-width:4px
    style B fill:#ffebee,stroke:#c62828,stroke-width:4px
    style C fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style D fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style G fill:#fff9c4,stroke:#f57f17,stroke-width:3px
    style H fill:#fff9c4,stroke:#f57f17,stroke-width:3px
```

## 4. Schema 核心模块详解

Schema 包是整个框架的基础，定义了核心数据结构和接口。

### 4.1 核心数据结构

#### Document 文档结构

```go
type Document struct {
    PageContent string         // 文档内容
    Metadata    map[string]any // 元数据（如来源、作者等）
    Score       float32        // 相似度分数（用于检索结果）
}
```

**用途**：
- 表示一段文本内容及其元数据
- 在向量检索、文档加载、RAG 系统中广泛使用
- Score 字段用于存储相似度搜索的分数

#### AgentAction 代理动作

```go
type AgentAction struct {
    Tool      string  // 工具名称
    ToolInput string  // 工具输入
    Log       string  // 日志信息
    ToolID    string  // 工具ID
}
```

**用途**：
- 表示代理决定执行的动作
- 包含要调用的工具及其参数
- 用于 Agent 的规划和执行流程

#### AgentStep 代理步骤

```go
type AgentStep struct {
    Action      AgentAction  // 执行的动作
    Observation string       // 观察到的结果
}
```

**用途**：
- 记录代理执行的每一步
- Action 是代理的决策，Observation 是执行结果
- 构成代理的思维链（Chain of Thought）

#### AgentFinish 代理完成

```go
type AgentFinish struct {
    ReturnValues map[string]any  // 返回值
    Log          string           // 日志
}
```

**用途**：
- 表示代理任务完成
- 包含最终的返回结果

### 4.2 核心接口

#### Retriever 检索器接口

```go
type Retriever interface {
    GetRelevantDocuments(ctx context.Context, query string) ([]Document, error)
}
```

**用途**：
- 定义文档检索的标准接口
- 向量数据库、全文搜索等都可以实现此接口
- 在 RAG（检索增强生成）系统中核心组件

#### Memory 记忆接口

```go
type Memory interface {
    MemoryVariables(context.Context) []string
    LoadMemoryVariables(context.Context, map[string]any) (map[string]any, error)
    SaveContext(context.Context, map[string]any, map[string]any) error
    Clear(context.Context) error
}
```

**用途**：
- 定义对话记忆管理接口
- 支持多轮对话的上下文管理
- 可实现不同的记忆策略（缓冲、摘要、向量等）

#### OutputParser 输出解析器接口

```go
type OutputParser[T any] interface {
    Parse(ctx context.Context, text string) (T, error)
    ParseWithPrompt(ctx context.Context, text string, prompt PromptValue) (T, error)
    GetFormatInstructions() string
    Type() string
}
```

**用途**：
- 解析 LLM 的输出为结构化数据
- 支持 JSON、列表、正则表达式等多种格式
- 提供格式化指令给 LLM

### 4.3 数据流转示意图

```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Chain** as **链/代理**
    participant **Memory** as **记忆**
    participant **LLM** as **语言模型**
    participant **VectorStore** as **向量存储**
    
    **User**->>**Chain**: 发送查询
    **Chain**->>**Memory**: LoadMemoryVariables<br/>加载历史对话
    **Memory**-->>**Chain**: 返回上下文
    **Chain**->>**VectorStore**: 检索相关文档<br/>GetRelevantDocuments
    **VectorStore**-->>**Chain**: 返回 []Document
    **Chain**->>**LLM**: 生成回答<br/>（带上下文+文档）
    **LLM**-->>**Chain**: 返回响应
    **Chain**->>**Memory**: SaveContext<br/>保存对话
    **Chain**-->>**User**: 返回结果
    
    Note over **Chain**,**VectorStore**: Schema.Document<br/>统一数据格式
    Note over **Chain**,**Memory**: Schema.Memory接口<br/>统一记忆管理
```

## 5. 模块职责总结

| 模块 | 职责 | 关键接口/类型 |
|------|------|---------------|
| **schema** | 定义核心数据结构和接口 | Document, Retriever, Memory |
| **llms** | 语言模型集成 | Model, GenerateContent |
| **chains** | 链式调用编排 | Chain, Call, Run |
| **agents** | 智能代理实现 | Agent, Executor |
| **memory** | 对话记忆管理 | ConversationBuffer, Summary |
| **embeddings** | 文本向量化 | Embedder, EmbedDocuments |
| **vectorstores** | 向量存储和检索 | VectorStore, SimilaritySearch |
| **tools** | 外部工具集成 | Tool, Calculator, Search |
| **documentloaders** | 文档加载 | Loader, Load |
| **textsplitter** | 文本分割 | TextSplitter, SplitDocuments |
| **prompts** | 提示词模板 | PromptTemplate, ChatPromptTemplate |
| **outputparser** | 输出解析 | OutputParser, StructuredOutputParser |
| **callbacks** | 回调机制 | Handler, Combining |

## 6. 设计模式与最佳实践

### 6.1 接口分离原则

每个模块都定义清晰的接口，例如：
- `Model` 接口定义 LLM 的行为
- `Retriever` 接口定义检索器的行为
- `Memory` 接口定义记忆管理的行为

这使得不同实现可以互相替换，增强了系统的灵活性。

### 6.2 组合优于继承

通过组合不同的组件来构建复杂功能：
- Chain 可以组合 LLM + Memory + Retriever
- Agent 可以组合 LLM + Tools + Memory
- 灵活配置，易于扩展

### 6.3 依赖注入

所有组件通过构造函数注入依赖：
```go
chain := chains.NewRetrievalQA(llm, retriever, memory)
```

便于测试和模拟（mocking）。

## 7. 扩展性

### 7.1 添加新的 LLM 提供商

实现 `llms.Model` 接口：
```go
type MyLLM struct { /* ... */ }

func (m *MyLLM) GenerateContent(ctx context.Context, messages []MessageContent, options ...CallOption) (*ContentResponse, error) {
    // 实现逻辑
}

func (m *MyLLM) Call(ctx context.Context, prompt string, options ...CallOption) (string, error) {
    // 实现逻辑
}
```

### 7.2 添加新的向量数据库

实现 `Retriever` 接口或完整的 VectorStore 接口。

### 7.3 添加新的工具

实现 `tools.Tool` 接口：
```go
type MyTool struct { /* ... */ }

func (t *MyTool) Name() string { return "my_tool" }
func (t *MyTool) Description() string { return "..." }
func (t *MyTool) Call(ctx context.Context, input string) (string, error) {
    // 工具逻辑
}
```

## 8. 总结

LangChainGo 通过清晰的分层架构和模块化设计，提供了：

1. **统一的抽象层**（Schema）：定义核心数据结构
2. **丰富的服务集成**：支持多种 LLM、向量数据库、工具
3. **强大的编排能力**：Chains 和 Agents 实现复杂工作流
4. **灵活的扩展性**：基于接口的设计易于扩展

这使得开发者能够快速构建从简单的问答系统到复杂的 AI 代理的各种应用。

