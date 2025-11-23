# LangChainGo LLMs 模块详解

## 1. LLMs 模块概述

LLMs（Large Language Models）模块是 LangChainGo 的核心模块之一，提供了与各种大语言模型交互的统一接口。该模块支持多种主流 LLM 提供商，实现了模型无关的抽象层。

### 核心特性

- **统一接口**：`Model` 接口抽象所有 LLM 操作
- **多模态支持**：文本、图片、音频等多种内容类型
- **流式响应**：支持实时流式输出
- **函数调用**：支持 Function Calling 和 Tool Use
- **提供商丰富**：支持 15+ 主流 LLM 提供商

## 2. 核心接口与数据结构

### 2.1 Model 接口

```go
type Model interface {
    // 生成内容 - 多模态消息序列
    GenerateContent(ctx context.Context, messages []MessageContent, options ...CallOption) (*ContentResponse, error)
    
    // 简单调用 - 单个文本提示（已弃用）
    Call(ctx context.Context, prompt string, options ...CallOption) (string, error)
}
```

### 2.2 ReasoningModel 接口

```go
type ReasoningModel interface {
    Model
    
    // 是否支持推理思考
    SupportsReasoning() bool
}
```

**用途**：
- 支持 OpenAI o1/o3 系列等推理模型
- 模型可以内部"思考"后再给出答案
- 提高复杂任务的回答质量

### 2.3 消息体系

#### ChatMessageType 消息类型

```go
type ChatMessageType string

const (
    ChatMessageTypeAI       ChatMessageType = "ai"       // AI 回复
    ChatMessageTypeHuman    ChatMessageType = "human"    // 用户输入
    ChatMessageTypeSystem   ChatMessageType = "system"   // 系统指令
    ChatMessageTypeFunction ChatMessageType = "function" // 函数调用结果
    ChatMessageTypeTool     ChatMessageType = "tool"     // 工具调用结果
    ChatMessageTypeGeneric  ChatMessageType = "generic"  // 通用消息
)
```

#### MessageContent 消息内容

```go
type MessageContent struct {
    Role  ChatMessageType  // 角色类型
    Parts []ContentPart    // 内容部分（可多模态）
}
```

#### ContentPart 内容部分

```go
type ContentPart interface {
    isPart()
}

// 文本内容
type TextContent struct {
    Text string
}

// 图片URL
type ImageURLContent struct {
    URL    string
    Detail string  // "low", "high" 等
}

// 二进制内容
type BinaryContent struct {
    MIMEType string
    Data     []byte
}

// 工具调用
type ToolCall struct {
    ID           string
    Type         string
    FunctionCall *FunctionCall
}

// 工具响应
type ToolCallResponse struct {
    ToolCallID string
    Name       string
    Content    string
}
```

### 2.4 响应数据结构

#### ContentResponse 响应

```go
type ContentResponse struct {
    Choices []*ContentChoice
}

type ContentChoice struct {
    Content          string         // 文本内容
    StopReason       string         // 停止原因
    GenerationInfo   map[string]any // 生成信息
    FuncCall         *FunctionCall  // 函数调用
    ToolCalls        []ToolCall     // 工具调用列表
    ReasoningContent string         // 推理内容（o1等模型）
}
```

## 3. LLM 消息流转流程

### 单次对话流程图

```mermaid
sequenceDiagram
    participant **App** as **应用程序**
    participant **LLM** as **LLM实例**
    participant **Client** as **HTTP客户端**
    participant **Provider** as **LLM提供商<br/>(OpenAI/Anthropic等)**
    
    **App**->>**LLM**: GenerateContent(messages)
    activate **LLM**
    
    Note over **LLM**: 1. 处理CallOptions<br/>（温度、MaxTokens等）
    
    Note over **LLM**: 2. 转换消息格式<br/>MessageContent → 提供商格式
    
    **LLM**->>**Client**: HTTP POST /v1/chat/completions
    activate **Client**
    
    **Client**->>**Provider**: 发送请求
    activate **Provider**
    
    **Provider**-->>**Client**: 返回响应
    deactivate **Provider**
    
    **Client**-->>**LLM**: 原始响应
    deactivate **Client**
    
    Note over **LLM**: 3. 解析响应<br/>提供商格式 → ContentResponse
    
    **LLM**-->>**App**: ContentResponse
    deactivate **LLM**
    
    Note over **App**: 提取 Choices[0].Content
```

### 流式对话流程图

```mermaid
sequenceDiagram
    participant **App** as **应用程序**
    participant **LLM** as **LLM实例**
    participant **Stream** as **SSE Stream**
    participant **Provider** as **LLM提供商**
    
    **App**->>**LLM**: GenerateContent(messages,<br/>WithStreaming())
    activate **LLM**
    
    **LLM**->>**Provider**: 建立SSE连接
    activate **Provider**
    
    **Provider**-->>**Stream**: 创建流
    activate **Stream**
    
    **LLM**-->>**App**: 返回 StreamReader
    deactivate **LLM**
    
    loop 流式接收
        **Provider**->>**Stream**: 发送数据块
        **App**->>**Stream**: Recv()
        **Stream**-->>**App**: ContentResponse chunk
        Note over **App**: 实时显示内容
    end
    
    **Stream**-->>**App**: io.EOF (结束)
    deactivate **Stream**
    deactivate **Provider**
```

## 4. 支持的 LLM 提供商

### 提供商架构图

```mermaid
graph TB
    subgraph "**LLM 接口层**"
        IFACE["**llms.Model**<br/>统一接口"]
    end
    
    subgraph "**OpenAI 生态**"
        OPENAI["**OpenAI**<br/>GPT-3.5/4/4o/o1"]
        AZURE["**Azure OpenAI**<br/>企业版"]
        OPENROUTER["**OpenRouter**<br/>多模型聚合"]
        GROQ["**Groq**<br/>高速推理"]
    end
    
    subgraph "**Anthropic**"
        CLAUDE["**Anthropic**<br/>Claude 3.x系列<br/>Opus/Sonnet/Haiku"]
    end
    
    subgraph "**Google**"
        GOOGLEAI["**Google AI**<br/>Gemini系列"]
        VERTEX["**Vertex AI**<br/>企业级AI平台"]
    end
    
    subgraph "**AWS**"
        BEDROCK["**AWS Bedrock**<br/>Claude/Llama/Titan"]
    end
    
    subgraph "**本地/开源**"
        OLLAMA["**Ollama**<br/>本地模型部署"]
        LOCAL["**Local**<br/>本地模型"]
        LLAMAFILE["**LlamaFile**<br/>单文件部署"]
    end
    
    subgraph "**其他提供商**"
        COHERE["**Cohere**<br/>Command系列"]
        MISTRAL["**Mistral AI**<br/>Mistral/Mixtral"]
        HUGGINGFACE["**HuggingFace**<br/>推理API"]
        ERNIE["**文心一言**<br/>百度ERNIE"]
        WATSONX["**IBM watsonx**<br/>企业AI"]
        CLOUDFLARE["**Cloudflare**<br/>Workers AI"]
        MARITACA["**Maritaca**<br/>葡萄牙语模型"]
    end
    
    IFACE --> OPENAI
    IFACE --> AZURE
    IFACE --> OPENROUTER
    IFACE --> GROQ
    IFACE --> CLAUDE
    IFACE --> GOOGLEAI
    IFACE --> VERTEX
    IFACE --> BEDROCK
    IFACE --> OLLAMA
    IFACE --> LOCAL
    IFACE --> LLAMAFILE
    IFACE --> COHERE
    IFACE --> MISTRAL
    IFACE --> HUGGINGFACE
    IFACE --> ERNIE
    IFACE --> WATSONX
    IFACE --> CLOUDFLARE
    IFACE --> MARITACA
    
    style IFACE fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style OPENAI fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style CLAUDE fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
    style GOOGLEAI fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style BEDROCK fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style OLLAMA fill:#fce4ec,stroke:#880e4f,stroke-width:2px
```

### 提供商对比表

| 提供商 | 包路径 | 主要模型 | 特点 | 适用场景 |
|--------|--------|----------|------|----------|
| **OpenAI** | `llms/openai` | GPT-4, GPT-4o, o1 | 最强大，Function Calling | 通用任务、复杂推理 |
| **Anthropic** | `llms/anthropic` | Claude 3 Opus/Sonnet/Haiku | 安全、长上下文 | 长文档分析、安全应用 |
| **Google AI** | `llms/googleai` | Gemini Pro/Ultra | 多模态、免费额度 | 图像理解、免费试用 |
| **AWS Bedrock** | `llms/bedrock` | Claude, Llama, Titan | 企业级、隐私保护 | 企业应用、合规要求 |
| **Ollama** | `llms/ollama` | Llama, Mistral, Qwen 等 | 本地部署、免费 | 隐私敏感、离线使用 |
| **Cohere** | `llms/cohere` | Command, Command R+ | 多语言支持 | 国际化应用 |
| **Mistral AI** | `llms/mistral` | Mistral, Mixtral | 开源、高性价比 | 成本敏感应用 |

## 5. 使用示例

### 5.1 基础文本生成

```go
import (
    "context"
    "github.com/tmc/langchaingo/llms"
    "github.com/tmc/langchaingo/llms/openai"
)

// 创建LLM实例
llm, err := openai.New(
    openai.WithModel("gpt-4"),
    openai.WithToken("your-api-key"),
)

// 简单调用
result, err := llms.GenerateFromSinglePrompt(ctx, llm, "什么是Go语言？")

// 或使用完整接口
messages := []llms.MessageContent{
    llms.TextParts(llms.ChatMessageTypeSystem, "你是一个友好的助手"),
    llms.TextParts(llms.ChatMessageTypeHuman, "什么是Go语言？"),
}
response, err := llm.GenerateContent(ctx, messages)
```

### 5.2 多模态输入（图像）

```go
messages := []llms.MessageContent{
    {
        Role: llms.ChatMessageTypeHuman,
        Parts: []llms.ContentPart{
            llms.TextPart("这张图片里有什么？"),
            llms.ImageURLPart("https://example.com/image.jpg"),
        },
    },
}

response, err := llm.GenerateContent(ctx, messages)
```

### 5.3 流式输出

```go
messages := []llms.MessageContent{
    llms.TextParts(llms.ChatMessageTypeHuman, "写一首关于Go语言的诗"),
}

// 使用流式选项
response, err := llm.GenerateContent(
    ctx, 
    messages,
    llms.WithStreaming(func(ctx context.Context, chunk []byte) error {
        fmt.Print(string(chunk))
        return nil
    }),
)
```

### 5.4 函数调用（Function Calling）

```go
// 定义函数
tools := []llms.Tool{
    {
        Type: "function",
        Function: &llms.FunctionDefinition{
            Name: "get_weather",
            Description: "获取指定城市的天气",
            Parameters: map[string]any{
                "type": "object",
                "properties": map[string]any{
                    "city": map[string]any{
                        "type": "string",
                        "description": "城市名称",
                    },
                },
                "required": []string{"city"},
            },
        },
    },
}

messages := []llms.MessageContent{
    llms.TextParts(llms.ChatMessageTypeHuman, "北京今天天气怎么样？"),
}

// 调用时传入工具
response, err := llm.GenerateContent(
    ctx,
    messages,
    llms.WithTools(tools),
)

// 检查是否有函数调用
if len(response.Choices[0].ToolCalls) > 0 {
    toolCall := response.Choices[0].ToolCalls[0]
    fmt.Printf("函数名: %s\n", toolCall.FunctionCall.Name)
    fmt.Printf("参数: %s\n", toolCall.FunctionCall.Arguments)
}
```

### 5.5 推理模型（o1 系列）

```go
llm, err := openai.New(
    openai.WithModel("o1-preview"),
)

// o1 模型不支持 system 消息，会自动转换
messages := []llms.MessageContent{
    llms.TextParts(llms.ChatMessageTypeHuman, 
        "解决这个数学问题：如果 x^2 + 5x + 6 = 0，求 x 的值"),
}

response, err := llm.GenerateContent(ctx, messages)

// 可以查看推理过程
if choice := response.Choices[0]; choice.ReasoningContent != "" {
    fmt.Printf("推理过程：%s\n", choice.ReasoningContent)
}
fmt.Printf("答案：%s\n", response.Choices[0].Content)
```

## 6. CallOptions 配置选项

### 通用选项

```go
type CallOptions struct {
    Model             string         // 模型名称
    Temperature       float64        // 温度（创造性）0-2
    MaxTokens         int            // 最大令牌数
    TopP              float64        // 核采样
    TopK              int            // TopK采样
    Seed              int            // 随机种子
    FrequencyPenalty  float64        // 频率惩罚
    PresencePenalty   float64        // 存在惩罚
    StopWords         []string       // 停止词
    ResponseFormat    map[string]any // 响应格式（如JSON）
    StreamingFunc     StreamingFunc  // 流式回调
}
```

### 使用示例

```go
response, err := llm.GenerateContent(ctx, messages,
    llms.WithModel("gpt-4"),
    llms.WithTemperature(0.7),
    llms.WithMaxTokens(2000),
    llms.WithTopP(0.95),
    llms.WithStopWords([]string{"结束", "完毕"}),
)
```

## 7. 错误处理

### 标准错误类型

```go
import "github.com/tmc/langchaingo/llms"

if err != nil {
    // 认证错误
    if llms.IsAuthenticationError(err) {
        log.Fatal("API密钥无效")
    }
    
    // 限流错误
    if llms.IsRateLimitError(err) {
        log.Println("请求过快，等待重试...")
        time.Sleep(time.Second * 5)
    }
    
    // 内容过滤错误
    if llms.IsContentFilterError(err) {
        log.Println("内容被过滤")
    }
}
```

## 8. 模型能力检测

### OpenAI 模型能力

```go
type ModelCapability struct {
    Pattern          string
    SupportsSystem   bool  // 是否支持system消息
    SupportsThinking bool  // 是否支持推理
    SupportsCaching  bool  // 是否支持缓存
}

// o1/o3 系列不支持 system 消息
// GPT-4 系列支持 system 消息
// Claude 支持 prompt caching
```

## 9. 高级特性

### 9.1 Prompt Caching（提示词缓存）

支持提供商：Anthropic Claude

```go
// Claude 会自动缓存长提示词
messages := []llms.MessageContent{
    {
        Role: llms.ChatMessageTypeSystem,
        Parts: []llms.ContentPart{
            llms.TextPart(longSystemPrompt), // 长系统提示
        },
    },
    llms.TextParts(llms.ChatMessageTypeHuman, "用户问题"),
}

// 后续请求可以重用缓存，降低成本
```

### 9.2 结构化输出

```go
// JSON 模式
response, err := llm.GenerateContent(ctx, messages,
    llms.WithJSONMode(),
)

// 或者指定 JSON Schema
schema := map[string]any{
    "type": "object",
    "properties": map[string]any{
        "name": map[string]any{"type": "string"},
        "age":  map[string]any{"type": "integer"},
    },
    "required": []string{"name", "age"},
}

response, err := llm.GenerateContent(ctx, messages,
    llms.WithResponseFormat(schema),
)
```

## 10. 性能优化建议

### 10.1 选择合适的模型

| 任务类型 | 推荐模型 | 理由 |
|---------|---------|------|
| **简单问答** | GPT-3.5-turbo, Claude Haiku | 快速、便宜 |
| **复杂推理** | GPT-4, Claude Opus, o1 | 准确性高 |
| **代码生成** | GPT-4, Claude Sonnet | 代码理解好 |
| **长文档** | Claude 3 (100K上下文) | 长上下文支持 |
| **本地部署** | Ollama (Llama 3, Qwen) | 隐私、免费 |

### 10.2 调整参数优化

```go
// 降低创造性，提高确定性
llms.WithTemperature(0.2)

// 限制输出长度，降低成本
llms.WithMaxTokens(500)

// 使用流式输出，提升用户体验
llms.WithStreaming(streamFunc)
```

### 10.3 使用缓存

```go
import "github.com/tmc/langchaingo/llms/cache"

// 创建带缓存的LLM
cachedLLM, err := cache.NewCache(llm, cache.InMemoryCache())

// 相同的请求会命中缓存
response1, _ := llm.GenerateContent(ctx, messages)
response2, _ := llm.GenerateContent(ctx, messages) // 命中缓存
```

## 11. 总结

LLMs 模块是 LangChainGo 的基础设施，提供了：

1. **统一抽象**：`Model` 接口屏蔽提供商差异
2. **丰富生态**：支持 15+ 主流提供商
3. **多模态**：文本、图像、音频等
4. **高级功能**：流式、函数调用、推理模型
5. **灵活配置**：CallOptions 精细控制
6. **错误处理**：标准化错误类型

这使得开发者可以：
- 轻松切换不同的 LLM 提供商
- 利用最新的模型能力（如 Function Calling、Vision）
- 根据需求优化性能和成本
- 构建可靠的生产级 AI 应用

