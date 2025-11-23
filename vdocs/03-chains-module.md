# LangChainGo Chains 链式调用模块详解

## 1. Chains 模块概述

Chains（链）是 LangChainGo 的核心编排模块，用于将多个组件（LLM、Prompt、Memory、工具等）组合成可执行的工作流。通过 Chain，可以构建从简单的 LLM 调用到复杂的多步骤推理流程。

### 核心概念

- **可组合性**：将多个步骤组合成一个执行单元
- **记忆管理**：自动处理对话历史和上下文
- **统一接口**：所有 Chain 实现相同的接口
- **回调支持**：集成回调机制进行监控和日志

## 2. Chain 核心接口

### 2.1 Chain 接口定义

```go
type Chain interface {
    // 执行链的核心逻辑
    Call(ctx context.Context, inputs map[string]any, options ...ChainCallOption) (map[string]any, error)
    
    // 获取记忆
    GetMemory() schema.Memory
    
    // 获取输入键
    GetInputKeys() []string
    
    // 获取输出键
    GetOutputKeys() []string
}
```

### 2.2 Chain 执行函数

```go
// Call - 标准调用方式，处理记忆和回调
func Call(ctx context.Context, c Chain, inputValues map[string]any, options ...ChainCallOption) (map[string]any, error)

// Run - 简化调用（单输入单输出）
func Run(ctx context.Context, c Chain, input any, options ...ChainCallOption) (string, error)

// Predict - 预测调用（多输入单输出）
func Predict(ctx context.Context, c Chain, inputValues map[string]any, options ...ChainCallOption) (string, error)

// Apply - 批量异步调用
func Apply(ctx context.Context, c Chain, inputValues []map[string]any, maxWorkers int, options ...ChainCallOption) ([]map[string]any, error)
```

## 3. Chain 类型架构

### Chain 类型分类图

```mermaid
graph TB
    subgraph "**核心Chain类型**"
        CHAIN["**Chain接口**<br/>统一抽象"]
    end
    
    subgraph "**基础Chain**"
        LLM["**LLMChain**<br/>基础LLM调用<br/>Prompt+LLM+Parser"]
        CONVERSATION["**ConversationChain**<br/>对话链<br/>带记忆的多轮对话"]
    end
    
    subgraph "**检索增强Chain**"
        RETRIEVAL["**RetrievalQA**<br/>检索问答<br/>向量检索+生成"]
        CONVERSATIONAL_RETRIEVAL["**ConversationalRetrievalQA**<br/>对话式检索<br/>多轮检索问答"]
    end
    
    subgraph "**文档处理Chain**"
        STUFF["**StuffDocuments**<br/>直接填充<br/>所有文档一次性输入"]
        MAPREDUCE["**MapReduceDocuments**<br/>映射归约<br/>并行处理后合并"]
        REFINE["**RefineDocuments**<br/>迭代精炼<br/>逐步改进答案"]
        MAPRERANK["**MapRerankDocuments**<br/>映射重排<br/>评分后选择最佳"]
    end
    
    subgraph "**编排Chain**"
        SEQUENTIAL["**SequentialChain**<br/>顺序链<br/>多个链依次执行"]
        TRANSFORM["**TransformChain**<br/>转换链<br/>数据转换"]
    end
    
    subgraph "**特殊用途Chain**"
        API["**APIChain**<br/>API调用链<br/>LLM生成API调用"]
        SQL["**SQLDatabaseChain**<br/>SQL链<br/>自然语言查询数据库"]
        LLMMATH["**LLMMathChain**<br/>数学链<br/>数学计算"]
        CONSTITUTIONAL["**ConstitutionalChain**<br/>宪法链<br/>内容审查和改进"]
        SUMMARIZATION["**SummarizationChain**<br/>摘要链<br/>文档摘要"]
    end
    
    CHAIN --> LLM
    CHAIN --> CONVERSATION
    CHAIN --> RETRIEVAL
    CHAIN --> CONVERSATIONAL_RETRIEVAL
    CHAIN --> STUFF
    CHAIN --> MAPREDUCE
    CHAIN --> REFINE
    CHAIN --> MAPRERANK
    CHAIN --> SEQUENTIAL
    CHAIN --> TRANSFORM
    CHAIN --> API
    CHAIN --> SQL
    CHAIN --> LLMMATH
    CHAIN --> CONSTITUTIONAL
    CHAIN --> SUMMARIZATION
    
    LLM -.组合.-> CONVERSATION
    LLM -.组合.-> RETRIEVAL
    RETRIEVAL -.组合.-> CONVERSATIONAL_RETRIEVAL
    LLM -.组合.-> STUFF
    STUFF -.组合.-> MAPREDUCE
    
    style CHAIN fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style LLM fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style RETRIEVAL fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style SEQUENTIAL fill:#fff3e0,stroke:#e65100,stroke-width:2px
```

## 4. 核心 Chain 类型详解

### 4.1 LLMChain - 基础链

**结构**：
```go
type LLMChain struct {
    Prompt           prompts.FormatPrompter  // 提示词模板
    LLM              llms.Model               // 语言模型
    Memory           schema.Memory            // 记忆
    OutputParser     schema.OutputParser[any] // 输出解析器
    CallbacksHandler callbacks.Handler        // 回调处理器
    OutputKey        string                   // 输出键名
}
```

**执行流程**：
```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Chain** as **LLMChain**
    participant **Prompt** as **Prompt模板**
    participant **LLM** as **语言模型**
    participant **Parser** as **输出解析器**
    
    **User**->>**Chain**: Call(inputs)
    **Chain**->>**Prompt**: FormatPrompt(inputs)
    **Prompt**-->>**Chain**: 格式化的提示词
    **Chain**->>**LLM**: GenerateFromSinglePrompt
    **LLM**-->>**Chain**: 原始输出
    **Chain**->>**Parser**: ParseWithPrompt
    **Parser**-->>**Chain**: 解析后的输出
    **Chain**-->>**User**: {OutputKey: 结果}
```

**使用示例**：
```go
// 创建提示词模板
template := "你是一个{role}。回答这个问题：{question}"
prompt := prompts.NewPromptTemplate(template, []string{"role", "question"})

// 创建 LLMChain
chain := chains.NewLLMChain(llm, prompt)

// 调用
result, err := chains.Call(ctx, chain, map[string]any{
    "role":     "历史学家",
    "question": "秦始皇是谁？",
})

// 或使用 Run（单输入单输出）
answer, err := chains.Run(ctx, chain, "秦始皇是谁？")
```

### 4.2 RetrievalQA - 检索问答链

**结构**：
```go
type RetrievalQA struct {
    Retriever             schema.Retriever  // 检索器（向量数据库）
    CombineDocumentsChain Chain              // 文档合并链
    InputKey              string             // 输入键（默认"query"）
    ReturnSourceDocuments bool               // 是否返回源文档
}
```

**执行流程**：
```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Chain** as **RetrievalQA**
    participant **Retriever** as **检索器**
    participant **CombineChain** as **文档合并链**
    participant **LLM** as **语言模型**
    
    **User**->>**Chain**: Call({query: "问题"})
    **Chain**->>**Retriever**: GetRelevantDocuments(query)
    **Retriever**-->>**Chain**: []Document (相关文档)
    
    Note over **Chain**: 准备文档+问题
    
    **Chain**->>**CombineChain**: Call({question, documents})
    **CombineChain**->>**LLM**: 生成答案<br/>(基于文档)
    **LLM**-->>**CombineChain**: 答案
    **CombineChain**-->>**Chain**: 结果
    **Chain**-->>**User**: {answer, source_documents?}
```

**使用示例**：
```go
// 假设已有向量存储 store
retriever := vectorstores.ToRetriever(store, 3) // 检索3个文档

// 方式1：使用默认的 Stuff 文档合并链
chain := chains.NewRetrievalQAFromLLM(llm, retriever)

// 方式2：自定义文档合并链
combineChain := chains.LoadStuffQA(llm)
chain := chains.NewRetrievalQA(combineChain, retriever)

// 设置返回源文档
chain.ReturnSourceDocuments = true

// 执行查询
result, err := chains.Call(ctx, chain, map[string]any{
    "query": "什么是RAG？",
})

answer := result["answer"].(string)
docs := result["source_documents"].([]schema.Document)
```

### 4.3 ConversationChain - 对话链

**特点**：
- 自动管理对话历史
- 支持多种记忆类型
- 保持上下文连贯性

**使用示例**：
```go
// 创建对话记忆
memory := memory.NewConversationBuffer()

// 创建对话链
chain := chains.NewConversation(llm, memory)

// 多轮对话
chains.Run(ctx, chain, "你好，我叫小明")
// 回复：你好小明！

chains.Run(ctx, chain, "我的名字是什么？")
// 回复：你的名字是小明
```

### 4.4 SequentialChain - 顺序链

**结构**：
```go
type SequentialChain struct {
    Chains       []Chain          // 子链列表
    InputKeys    []string         // 输入键
    OutputKeys   []string         // 输出键
    ReturnAll    bool             // 是否返回所有中间结果
}
```

**执行流程**：
```mermaid
graph LR
    INPUT["**输入**<br/>{query}"]
    
    subgraph "**SequentialChain**"
        CHAIN1["**Chain 1**<br/>翻译成英文"]
        CHAIN2["**Chain 2**<br/>生成摘要"]
        CHAIN3["**Chain 3**<br/>翻译回中文"]
    end
    
    OUTPUT["**输出**<br/>{result}"]
    
    INPUT --> CHAIN1
    CHAIN1 -->|english_text| CHAIN2
    CHAIN2 -->|summary| CHAIN3
    CHAIN3 --> OUTPUT
    
    style INPUT fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style OUTPUT fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style CHAIN1 fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style CHAIN2 fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style CHAIN3 fill:#fff3e0,stroke:#e65100,stroke-width:2px
```

**使用示例**：
```go
// 第一个链：提取关键信息
chain1 := chains.NewLLMChain(llm, prompt1)
chain1.OutputKey = "key_info"

// 第二个链：生成摘要
chain2 := chains.NewLLMChain(llm, prompt2)
chain2.OutputKey = "summary"

// 第三个链：翻译
chain3 := chains.NewLLMChain(llm, prompt3)
chain3.OutputKey = "translated"

// 创建顺序链
seqChain := chains.NewSequentialChain(
    []chains.Chain{chain1, chain2, chain3},
    []string{"input_text"},
    []string{"translated"},
)

// 执行
result, err := chains.Call(ctx, seqChain, map[string]any{
    "input_text": "长篇文章...",
})
```

## 5. 文档处理 Chain 策略

### 5.1 四种文档处理策略对比

```mermaid
graph TB
    subgraph "**Stuff Strategy**<br/>**直接填充**"
        S1["**所有文档**"] --> S2["**一次性组合**"]
        S2 --> S3["**单次LLM调用**"]
        S3 --> S4["**最终答案**"]
    end
    
    subgraph "**Map-Reduce Strategy**<br/>**映射归约**"
        M1["**文档1**"] --> M4["**LLM调用1**"]
        M2["**文档2**"] --> M5["**LLM调用2**"]
        M3["**文档3**"] --> M6["**LLM调用3**"]
        M4 --> M7["**合并结果**"]
        M5 --> M7
        M6 --> M7
        M7 --> M8["**最终LLM调用**"]
        M8 --> M9["**最终答案**"]
    end
    
    subgraph "**Refine Strategy**<br/>**迭代精炼**"
        R1["**文档1**"] --> R4["**LLM: 初始答案**"]
        R2["**文档2**<br/>+初始答案"] --> R5["**LLM: 精炼答案1**"]
        R3["**文档3**<br/>+精炼答案1"] --> R6["**LLM: 精炼答案2**"]
        R6 --> R7["**最终答案**"]
    end
    
    subgraph "**Map-Rerank Strategy**<br/>**映射重排**"
        MR1["**文档1**"] --> MR4["**LLM: 答案+分数**"]
        MR2["**文档2**"] --> MR5["**LLM: 答案+分数**"]
        MR3["**文档3**"] --> MR6["**LLM: 答案+分数**"]
        MR4 --> MR7["**选择最高分**"]
        MR5 --> MR7
        MR6 --> MR7
        MR7 --> MR8["**最佳答案**"]
    end
    
    style S2 fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style M7 fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style R5 fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style MR7 fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
```

### 5.2 策略选择指南

| 策略 | 适用场景 | 优点 | 缺点 |
|------|---------|------|------|
| **Stuff** | 文档少且短 | 简单快速，上下文完整 | 受token限制，文档多会失败 |
| **Map-Reduce** | 文档多 | 可处理大量文档，可并行 | 损失文档间关联，成本高 |
| **Refine** | 需要精确答案 | 逐步改进，质量高 | 串行执行，速度慢 |
| **Map-Rerank** | 需要最佳答案 | 自动选择最佳，质量可控 | 每个文档都调用LLM，成本高 |

### 5.3 使用示例

```go
// Stuff 策略（默认）
chain := chains.LoadStuffQA(llm)

// Map-Reduce 策略
chain := chains.LoadMapReduceQA(llm)

// Refine 策略
chain := chains.LoadRefineQA(llm)

// Map-Rerank 策略
chain := chains.LoadMapRerankQA(llm)

// 在 RetrievalQA 中使用
retrievalChain := chains.NewRetrievalQA(chain, retriever)
```

## 6. 特殊用途 Chain

### 6.1 SQLDatabaseChain - SQL 查询链

**功能**：将自然语言转换为 SQL 查询并执行

```go
// 连接数据库
db, err := sql.Open("postgres", connString)

// 创建 SQL Chain
chain := chains.NewSQLDatabaseChain(llm, db)

// 自然语言查询
result, err := chains.Run(ctx, chain, "有多少用户注册了？")
// 自动生成并执行：SELECT COUNT(*) FROM users;
```

### 6.2 LLMMathChain - 数学计算链

**功能**：使用 LLM 理解数学问题，调用计算器求解

```go
chain := chains.NewLLMMath(llm)

result, err := chains.Run(ctx, chain, "13的平方根乘以4等于多少？")
// LLM 识别公式：sqrt(13) * 4
// 计算器执行：14.422...
```

### 6.3 SummarizationChain - 摘要链

**功能**：文档摘要生成

```go
// 加载文档
docs := []schema.Document{
    {PageContent: "长篇文章内容..."},
}

// 创建摘要链（使用 Map-Reduce 策略）
chain := chains.LoadSummarizationChain(llm)

// 生成摘要
result, err := chains.Call(ctx, chain, map[string]any{
    "input_documents": docs,
})

summary := result["text"].(string)
```

### 6.4 ConstitutionalChain - 宪法链

**功能**：根据预定义规则审查和改进 LLM 输出

```go
// 定义规则
principles := []chains.ConstitutionalPrinciple{
    {
        CritiqueRequest: "识别响应中的有害内容",
        RevisionRequest: "重写响应，移除有害内容",
    },
}

// 创建宪法链
constitutionalChain := chains.NewConstitutionalChain(
    baseChain,
    llm,
    principles,
)

// 执行会自动审查和修正
result, err := chains.Call(ctx, constitutionalChain, inputs)
```

## 7. Chain 执行机制

### 7.1 完整执行流程

```mermaid
sequenceDiagram
    participant **App** as **应用**
    participant **Call** as **chains.Call**
    participant **Memory** as **Memory**
    participant **Chain** as **Chain.Call**
    participant **Callback** as **Callbacks**
    
    **App**->>**Call**: Call(chain, inputs)
    activate **Call**
    
    **Call**->>**Memory**: LoadMemoryVariables(inputs)
    **Memory**-->>**Call**: 历史上下文
    
    Note over **Call**: 合并 inputs + 上下文
    
    **Call**->>**Callback**: HandleChainStart
    
    **Call**->>**Chain**: chain.Call(fullInputs)
    activate **Chain**
    
    Note over **Chain**: 执行链逻辑<br/>(Prompt+LLM+Parse)
    
    **Chain**-->>**Call**: outputs
    deactivate **Chain**
    
    **Call**->>**Callback**: HandleChainEnd
    
    **Call**->>**Memory**: SaveContext(inputs, outputs)
    
    **Call**-->>**App**: 最终输出
    deactivate **Call**
```

### 7.2 批量异步执行

```go
// 准备多个输入
inputs := []map[string]any{
    {"question": "什么是Go？"},
    {"question": "什么是Python？"},
    {"question": "什么是Rust？"},
}

// 并行执行（最多5个worker）
results, err := chains.Apply(ctx, chain, inputs, 5)

// results[0] 对应 inputs[0]
// results[1] 对应 inputs[1]
// results[2] 对应 inputs[2]
```

## 8. 实战案例

### 案例1：多轮对话 RAG 系统

```go
// 1. 创建向量存储和检索器
store, _ := chroma.New(/* ... */)
retriever := vectorstores.ToRetriever(store, 5)

// 2. 创建对话记忆
memory := memory.NewConversationBuffer()

// 3. 创建对话式检索链
chain := chains.NewConversationalRetrievalQA(llm, retriever, memory)

// 4. 多轮对话
chains.Run(ctx, chain, "什么是LangChain？")
// 返回：LangChain是一个...

chains.Run(ctx, chain, "它有哪些主要功能？")
// 返回：它的主要功能包括...（能记住上一轮在讨论LangChain）
```

### 案例2：文档分析管道

```go
// 1. 加载文档
loader := documentloaders.NewText("report.txt")
docs, _ := loader.Load(ctx)

// 2. 分割文档
splitter := textsplitter.NewRecursiveCharacter()
chunks, _ := splitter.SplitDocuments(docs)

// 3. 创建处理链
// Chain 1: 提取关键点
extractChain := chains.NewLLMChain(llm, extractPrompt)
extractChain.OutputKey = "key_points"

// Chain 2: 生成摘要
summaryChain := chains.NewLLMChain(llm, summaryPrompt)
summaryChain.OutputKey = "summary"

// Chain 3: 生成建议
adviceChain := chains.NewLLMChain(llm, advicePrompt)
adviceChain.OutputKey = "advice"

// 4. 组合成顺序链
pipeline := chains.NewSequentialChain(
    []chains.Chain{extractChain, summaryChain, adviceChain},
    []string{"document"},
    []string{"key_points", "summary", "advice"},
)
pipeline.ReturnAll = true

// 5. 执行管道
result, _ := chains.Call(ctx, pipeline, map[string]any{
    "document": docs[0].PageContent,
})

fmt.Println("关键点:", result["key_points"])
fmt.Println("摘要:", result["summary"])
fmt.Println("建议:", result["advice"])
```

### 案例3：智能客服系统

```go
// 1. 创建不同功能的链
// 分类链：识别用户意图
classifyChain := chains.NewLLMChain(llm, classifyPrompt)

// FAQ链：处理常见问题
faqChain := chains.NewRetrievalQAFromLLM(llm, faqRetriever)

// 工单链：创建工单
ticketChain := chains.NewLLMChain(llm, ticketPrompt)

// 2. 根据分类路由
func handleCustomerQuery(query string) string {
    // 分类
    category, _ := chains.Run(ctx, classifyChain, query)
    
    // 路由
    switch category {
    case "faq":
        answer, _ := chains.Run(ctx, faqChain, query)
        return answer
    case "complaint":
        ticket, _ := chains.Run(ctx, ticketChain, query)
        return "已创建工单：" + ticket
    default:
        return "转人工客服..."
    }
}
```

## 9. 最佳实践

### 9.1 Chain 选择指南

```mermaid
graph TD
    START["**选择Chain类型**"]
    
    Q1{"**需要检索<br/>外部知识？**"}
    Q2{"**需要多轮<br/>对话？**"}
    Q3{"**有多个<br/>处理步骤？**"}
    Q4{"**处理多个<br/>文档？**"}
    Q5{"**文档数量**"}
    
    START --> Q1
    Q1 -->|是| Q2
    Q1 -->|否| Q3
    
    Q2 -->|是| RES1["**ConversationalRetrievalQA**"]
    Q2 -->|否| RES2["**RetrievalQA**"]
    
    Q3 -->|是| RES3["**SequentialChain**"]
    Q3 -->|否| RES4["**LLMChain**"]
    
    Q4 -->|是| Q5
    Q4 -->|否| RES4
    
    Q5 -->|少| RES5["**StuffDocuments**"]
    Q5 -->|多| RES6["**MapReduceDocuments**"]
    
    style START fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style RES1 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES2 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES3 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES4 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES5 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES6 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 9.2 性能优化

1. **使用批量处理**
```go
// 使用 Apply 并行处理多个请求
results, _ := chains.Apply(ctx, chain, inputs, 10)
```

2. **合理设置 MaxTokens**
```go
chains.Call(ctx, chain, inputs, chains.WithMaxTokens(500))
```

3. **选择合适的文档处理策略**
- 文档少用 Stuff
- 文档多用 Map-Reduce
- 需要精确用 Refine

### 9.3 错误处理

```go
result, err := chains.Call(ctx, chain, inputs)
if err != nil {
    if errors.Is(err, chains.ErrInvalidInputValues) {
        // 处理输入错误
    }
    if errors.Is(err, chains.ErrMultipleOutputsInRun) {
        // Run 只支持单输出
    }
    return err
}
```

## 10. 总结

Chains 模块是 LangChainGo 的编排引擎，提供了：

1. **统一接口**：Chain 接口抽象所有链操作
2. **丰富类型**：从基础 LLMChain 到复杂的 RetrievalQA
3. **灵活组合**：SequentialChain 实现多步骤编排
4. **记忆管理**：自动处理对话历史
5. **回调机制**：完整的监控和日志支持
6. **文档处理**：4种策略应对不同场景

通过 Chains，开发者可以：
- 快速构建问答系统
- 实现多轮对话
- 处理复杂的文档分析任务
- 组合多个步骤成完整工作流
- 构建生产级 AI 应用

