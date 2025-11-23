# LangChainGo 项目全面总结

## 📚 文档目录

本系列文档深入分析 LangChainGo 项目的架构、模块、原理和实践：

1. **[架构与核心Schema模块](./01-architecture-and-schema.md)** - 整体架构、设计理念、核心数据结构
2. **[LLMs模块详解](./02-llms-module.md)** - 语言模型集成、多模态支持、15+提供商
3. **[Chains链式调用模块](./03-chains-module.md)** - 工作流编排、文档处理策略、组合模式
4. **[Agents代理模块](./04-agents-module.md)** - 智能代理、工具调用、ReAct范式
5. **[Memory与存储模块](./05-memory-and-storage.md)** - 对话记忆、多种策略、持久化
6. **[Embeddings与VectorStores](./06-embeddings-vectorstores.md)** - 向量嵌入、向量数据库、RAG系统
7. **[数据处理模块](./07-data-processing.md)** - 文档加载、文本分割、提示词、输出解析
8. **[使用场景与案例](./08-use-cases-examples.md)** - 5大场景、完整代码、生产实践

## 🏗️ 项目架构概览

LangChainGo 是 LangChain 的 Go 语言实现，通过可组合性（Composability）构建强大的 LLM 应用。

### 核心设计原则

```mermaid
graph TB
    subgraph "**设计原则**"
        P1["**模块化**<br/>独立组件<br/>可自由组合"]
        P2["**接口驱动**<br/>统一抽象<br/>易于扩展"]
        P3["**提供商无关**<br/>支持多种服务<br/>轻松切换"]
        P4["**类型安全**<br/>Go强类型<br/>编译时检查"]
    end
    
    subgraph "**核心价值**"
        V1["**快速开发**<br/>高级抽象<br/>减少样板代码"]
        V2["**生产就绪**<br/>错误处理<br/>性能优化"]
        V3["**可扩展**<br/>自定义组件<br/>满足特殊需求"]
    end
    
    P1 --> V1
    P2 --> V3
    P3 --> V1
    P4 --> V2
    
    style P1 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style P2 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style P3 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style P4 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style V1 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style V2 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style V3 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 系统架构全景图

```mermaid
graph TB
    subgraph "**应用层**"
        APP["**AI应用**<br/>问答、客服、代码助手、分析"]
    end
    
    subgraph "**编排层**"
        CHAINS["**Chains**<br/>链式调用<br/>工作流编排"]
        AGENTS["**Agents**<br/>智能代理<br/>自主决策"]
    end
    
    subgraph "**核心抽象层**"
        SCHEMA["**Schema**<br/>核心接口<br/>数据结构"]
        MEMORY["**Memory**<br/>对话记忆<br/>上下文管理"]
        CALLBACKS["**Callbacks**<br/>回调机制<br/>监控日志"]
    end
    
    subgraph "**服务接入层**"
        LLMS["**LLMs**<br/>OpenAI/Anthropic/Google<br/>15+提供商"]
        EMBEDDINGS["**Embeddings**<br/>OpenAI/HuggingFace<br/>本地模型"]
        VECTORSTORES["**VectorStores**<br/>Chroma/Pinecone/pgvector<br/>10+向量数据库"]
        TOOLS["**Tools**<br/>搜索/计算/数据库<br/>自定义工具"]
    end
    
    subgraph "**数据处理层**"
        LOADERS["**DocumentLoaders**<br/>PDF/HTML/CSV<br/>多格式支持"]
        SPLITTERS["**TextSplitters**<br/>智能分割<br/>保留语义"]
        PROMPTS["**Prompts**<br/>模板管理<br/>变量插值"]
        PARSERS["**OutputParsers**<br/>结构化输出<br/>类型安全"]
    end
    
    APP --> CHAINS
    APP --> AGENTS
    
    CHAINS --> MEMORY
    CHAINS --> SCHEMA
    CHAINS --> CALLBACKS
    AGENTS --> MEMORY
    AGENTS --> SCHEMA
    AGENTS --> CALLBACKS
    
    CHAINS --> LLMS
    CHAINS --> PROMPTS
    CHAINS --> PARSERS
    AGENTS --> LLMS
    AGENTS --> TOOLS
    
    LLMS --> EMBEDDINGS
    EMBEDDINGS --> VECTORSTORES
    LOADERS --> SPLITTERS
    SPLITTERS --> VECTORSTORES
    
    style APP fill:#ffebee,stroke:#c62828,stroke-width:3px
    style CHAINS fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style AGENTS fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style SCHEMA fill:#f3e5f5,stroke:#4a148c,stroke-width:3px
    style LLMS fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style VECTORSTORES fill:#e1f5fe,stroke:#01579b,stroke-width:2px
```

## 📦 核心模块详解

### 1. Schema - 核心数据结构

**职责**：定义统一的数据结构和接口

**关键类型**：
- `Document` - 文档表示（内容+元数据+分数）
- `AgentAction/AgentStep/AgentFinish` - Agent行为
- `Retriever` - 检索器接口
- `Memory` - 记忆管理接口

**设计价值**：
- 统一抽象，屏蔽实现差异
- 类型安全，编译时检查
- 易于扩展，添加新实现

### 2. LLMs - 语言模型

**支持提供商**：
- **OpenAI**: GPT-3.5/4/4o/o1 系列
- **Anthropic**: Claude 3 Opus/Sonnet/Haiku
- **Google**: Gemini Pro/Ultra, Vertex AI
- **AWS**: Bedrock (Claude/Llama/Titan)
- **本地**: Ollama, LlamaFile
- **其他**: Cohere, Mistral, 文心一言等

**核心能力**：
- 文本生成
- 多模态（文本+图像）
- 流式输出
- Function Calling
- 推理模式（o1系列）

### 3. Chains - 链式调用

**核心链类型**：

| Chain类型 | 用途 | 适用场景 |
|----------|------|---------|
| **LLMChain** | 基础LLM调用 | 简单问答 |
| **RetrievalQA** | 检索问答 | 知识库问答 |
| **ConversationalRetrievalQA** | 对话式检索 | 多轮知识库问答 |
| **SequentialChain** | 顺序执行 | 多步骤流程 |
| **SQLDatabaseChain** | SQL查询 | 数据库问答 |
| **SummarizationChain** | 文档摘要 | 长文档处理 |

**文档处理策略**：
- **Stuff**: 直接填充（文档少）
- **Map-Reduce**: 并行处理（文档多）
- **Refine**: 迭代精炼（高质量）
- **Map-Rerank**: 重排序（最佳答案）

### 4. Agents - 智能代理

**Agent类型**：
- **OneShotZeroAgent (MRKL)**: 通用代理，ReAct范式
- **OpenAIFunctionsAgent**: 原生Function Calling
- **ConversationalAgent**: 对话代理，带记忆

**执行流程**：
```
观察 → 思考 → 规划 → 行动 → 观察 → ...（循环）
```

**工具系统**：
- 内置工具：Calculator, SerpAPI, Wikipedia, SQLDatabase等
- 自定义工具：实现`Tool`接口即可
- 工具描述：让LLM理解何时使用

### 5. Memory - 记忆管理

**记忆策略**：

| 类型 | 适用场景 | 优点 |
|------|---------|------|
| **ConversationBuffer** | 短对话 | 完整历史 |
| **ConversationBufferWindow** | 长对话 | 控制窗口大小 |
| **ConversationTokenBuffer** | Token敏感 | 精确控制成本 |
| **ConversationSummary** | 超长对话 | LLM生成摘要 |
| **VectorStoreMemory** | 知识库 | 语义检索历史 |

**持久化支持**：
- SQLite（本地）
- PostgreSQL（关系数据库）
- Redis（缓存）
- MongoDB（文档数据库）

### 6. Embeddings & VectorStores

**Embedding提供商**：
- OpenAI, HuggingFace, Jina AI, Voyage AI
- Google Vertex AI, AWS Bedrock
- Cybertron（本地）

**向量数据库**：
- **开发**: Chroma（轻量、Docker）
- **生产**: Pinecone（托管）, Qdrant（高性能）
- **混合**: pgvector（PostgreSQL+向量）
- **分布式**: Milvus（亿级规模）

**RAG工作流**：
```
文档加载 → 分割 → 向量化 → 存储
                               ↓
用户查询 → 向量化 → 相似度搜索 → 检索文档
                               ↓
            文档+查询 → LLM → 生成答案
```

### 7. 数据处理

**DocumentLoaders**：
- Text, PDF, HTML, CSV
- Notion, Directory批量加载
- AssemblyAI音频转录

**TextSplitters**：
- **RecursiveCharacter**: 智能分割（推荐）
- **Token**: 精确控制Token数
- **Code**: 代码结构感知
- **Markdown**: 保留格式

**Prompts**：
- PromptTemplate: 变量插值
- ChatPromptTemplate: 多轮对话
- FewShotPromptTemplate: Few-shot学习
- Jinja2支持: 复杂逻辑

**OutputParsers**：
- StructuredOutputParser: JSON对象
- CommaSeparatedListParser: 列表
- RegexParser: 正则提取

## 🎯 使用场景与选择指南

### 场景1：简单问答

```go
// 推荐方案：LLMChain
llm, _ := openai.New()
prompt := prompts.NewPromptTemplate("回答：{question}", []string{"question"})
chain := chains.NewLLMChain(llm, prompt)
```

### 场景2：知识库问答

```go
// 推荐方案：RetrievalQA + VectorStore
retriever := vectorstores.ToRetriever(store, 5)
chain := chains.NewRetrievalQAFromLLM(llm, retriever)
```

### 场景3：多轮对话

```go
// 推荐方案：ConversationChain + Memory
memory := memory.NewConversationBufferWindow(10)
chain := chains.NewConversation(llm, memory)
```

### 场景4：需要工具（搜索、计算等）

```go
// 推荐方案：Agent + Tools
agent := agents.NewOneShotAgent(llm, []tools.Tool{search, calc})
executor := agents.NewExecutor(agent)
```

### 场景5：复杂多步骤流程

```go
// 推荐方案：SequentialChain
seq, _ := chains.NewSequentialChain(
    []chains.Chain{chain1, chain2, chain3},
    inputKeys,
    outputKeys,
)
```

## 🚀 快速开始

### 最小示例

```go
package main

import (
    "context"
    "fmt"
    "github.com/tmc/langchaingo/llms"
    "github.com/tmc/langchaingo/llms/openai"
)

func main() {
    llm, _ := openai.New()
    result, _ := llms.GenerateFromSinglePrompt(
        context.Background(),
        llm,
        "用一句话介绍Go语言",
    )
    fmt.Println(result)
}
```

### RAG系统示例

```go
// 1. 加载文档
loader := documentloaders.NewPDF("doc.pdf")
docs, _ := loader.Load(ctx)

// 2. 分割
splitter := textsplitter.NewRecursiveCharacter()
chunks, _ := splitter.SplitDocuments(docs)

// 3. 向量化并存储
embedder, _ := embeddings.NewEmbedder(llm)
store, _ := chroma.New(chroma.WithEmbedder(embedder))
store.AddDocuments(ctx, chunks)

// 4. 创建问答链
retriever := vectorstores.ToRetriever(store, 3)
chain := chains.NewRetrievalQAFromLLM(llm, retriever)

// 5. 查询
result, _ := chains.Call(ctx, chain, map[string]any{
    "query": "文档的主要内容是什么？",
})
```

### Agent示例

```go
// 1. 创建工具
search := serpapi.New(apiKey)
calc := calculator.New()

// 2. 创建Agent
agent := agents.NewOneShotAgent(llm, []tools.Tool{search, calc})
executor := agents.NewExecutor(agent)

// 3. 执行任务
result, _ := chains.Call(ctx, executor, map[string]any{
    "input": "SpaceX的创始人是谁？他今年多大？",
})
```

## 💡 最佳实践

### 1. 模块选择

```mermaid
graph TD
    START["**开始**"]
    
    Q1{"**预定义流程？**"}
    Q2{"**需要外部工具？**"}
    Q3{"**需要记忆？**"}
    
    START --> Q1
    Q1 -->|是| CHAIN["**使用Chain**"]
    Q1 -->|否| Q2
    
    Q2 -->|是| AGENT["**使用Agent**"]
    Q2 -->|否| CHAIN
    
    CHAIN --> Q3
    Q3 -->|是| MEM["**添加Memory**"]
    Q3 -->|否| DONE["**完成**"]
    MEM --> DONE
    
    AGENT --> DONE
    
    style START fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style CHAIN fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style AGENT fill:#fff9c4,stroke:#f57f17,stroke-width:2px
    style DONE fill:#ffebee,stroke:#c62828,stroke-width:2px
```

### 2. 性能优化

- **缓存**: LLM响应、Embeddings
- **批处理**: 批量添加文档
- **模型选择**: 简单任务用便宜模型
- **并行处理**: chains.Apply 批量执行

### 3. 成本控制

- **Chunk大小**: 根据模型调整（GPT-4用2000，GPT-3.5用1000）
- **检索数量**: 只检索必要的文档（3-5个）
- **Token限制**: WithMaxTokens 控制输出长度
- **流式输出**: 提升用户体验，不增加成本

### 4. 生产部署

```go
// 错误处理
if err != nil {
    if llms.IsRateLimitError(err) {
        // 限流重试
        time.Sleep(time.Second)
        retry()
    }
    if llms.IsAuthenticationError(err) {
        // 认证错误
        log.Fatal("Invalid API key")
    }
}

// 监控
type MonitoredLLM struct {
    llm    llms.Model
    metric *prometheus.CounterVec
}

// 限流
limiter := rate.NewLimiter(rate.Every(100*time.Millisecond), 10)
limiter.Wait(ctx)
```

## 📊 模块对比

### Chain vs Agent

| 特性 | Chain | Agent |
|------|-------|-------|
| **控制流** | 预定义、固定 | 动态、自主 |
| **适用** | 明确流程 | 需要推理 |
| **成本** | 低（调用少） | 高（迭代多） |
| **可预测性** | 高 | 较低 |

### Memory类型选择

| 对话长度 | 推荐Memory | 原因 |
|---------|-----------|------|
| 短（<10轮） | ConversationBuffer | 完整历史 |
| 中（10-50轮） | ConversationBufferWindow | 窗口控制 |
| 长（>50轮） | ConversationSummary | LLM摘要 |
| 超长+语义 | VectorStoreMemory | 语义检索 |

### VectorStore选择

| 阶段 | 推荐数据库 | 原因 |
|------|-----------|------|
| **开发** | Chroma | 轻量、Docker |
| **测试** | pgvector | 熟悉PostgreSQL |
| **生产** | Pinecone | 托管、免运维 |
| **大规模** | Milvus | 分布式、高性能 |
| **低延迟** | Redis | 内存存储 |

## 🔧 扩展性

### 自定义LLM

```go
type MyLLM struct{}

func (m *MyLLM) GenerateContent(ctx context.Context, messages []llms.MessageContent, options ...llms.CallOption) (*llms.ContentResponse, error) {
    // 实现自定义逻辑
}
```

### 自定义Tool

```go
type MyTool struct{}

func (t *MyTool) Name() string { return "my_tool" }
func (t *MyTool) Description() string { return "工具描述" }
func (t *MyTool) Call(ctx context.Context, input string) (string, error) {
    // 工具逻辑
}
```

### 自定义Chain

```go
type MyChain struct {
    llm    llms.Model
    memory schema.Memory
}

func (c *MyChain) Call(ctx context.Context, inputs map[string]any, options ...chains.ChainCallOption) (map[string]any, error) {
    // 自定义链逻辑
}

func (c *MyChain) GetMemory() schema.Memory { return c.memory }
func (c *MyChain) GetInputKeys() []string { return []string{"input"} }
func (c *MyChain) GetOutputKeys() []string { return []string{"output"} }
```

## 📈 性能基准

| 操作 | 耗时 | 优化建议 |
|------|------|---------|
| **LLM调用** | 1-5秒 | 使用流式输出 |
| **文档嵌入** | 0.1秒/doc | 批量处理 |
| **向量搜索** | <100ms | 使用索引、限制返回数 |
| **文档分割** | <10ms/doc | 预分割存储 |

## 🌟 总结

LangChainGo 提供了：

### 核心优势

1. **完整的模块化框架**
   - LLMs: 15+提供商
   - VectorStores: 10+数据库
   - Chains: 10+预定义链
   - Agents: 多种代理类型

2. **生产就绪**
   - 类型安全
   - 错误处理
   - 性能优化
   - 持久化支持

3. **灵活可扩展**
   - 接口驱动
   - 自定义组件
   - 组合优于继承

4. **丰富生态**
   - 多种文档加载器
   - 智能文本分割
   - 提示词工程
   - 结构化输出

### 适用场景

- ✅ **知识库问答**：RAG系统，企业文档检索
- ✅ **智能客服**：FAQ，意图识别，工单管理
- ✅ **代码助手**：代码理解，生成，审查
- ✅ **数据分析**：自然语言查询SQL，可视化
- ✅ **内容生成**：文章，产品描述，营销文案
- ✅ **AI代理**：自动化任务，工具调用

### 快速链接

- 📖 **官方文档**: https://tmc.github.io/langchaingo/docs/
- 💻 **GitHub**: https://github.com/tmc/langchaingo
- 💬 **Discord**: https://discord.gg/t9UbBQs2rG
- 📦 **Go Packages**: https://pkg.go.dev/github.com/tmc/langchaingo

---

**开始使用**：

```bash
go get github.com/tmc/langchaingo
```

**第一个应用**：

```go
llm, _ := openai.New()
result, _ := llms.GenerateFromSinglePrompt(ctx, llm, "Hello, LangChain!")
fmt.Println(result)
```

🚀 **开启你的 AI 应用开发之旅！**

