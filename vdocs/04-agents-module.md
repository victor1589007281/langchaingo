# LangChainGo Agents 代理模块详解

## 1. Agents 模块概述

Agents（智能代理）是 LangChainGo 中最高级的抽象，能够根据用户输入自主决策，动态选择和调用工具（Tools），直到完成任务。与 Chains 的预定义流程不同，Agent 具有推理和规划能力。

### 核心特点

- **自主决策**：根据任务动态选择下一步动作
- **工具调用**：能够使用外部工具（搜索、计算器、API等）
- **迭代执行**：通过观察-行动循环逐步完成任务
- **可扩展性**：轻松添加新工具扩展能力

## 2. Agent 核心概念

### 2.1 Agent 架构图

```mermaid
graph TB
    subgraph "**Agent系统架构**"
        USER["**用户输入**<br/>自然语言任务"]
        
        EXECUTOR["**Executor**<br/>执行器<br/>管理执行循环"]
        
        AGENT["**Agent**<br/>代理<br/>决策大脑"]
        
        LLM["**LLM**<br/>语言模型<br/>推理引擎"]
        
        TOOLS["**Tools**<br/>工具集<br/>外部能力"]
        
        MEMORY["**Memory**<br/>记忆<br/>历史上下文"]
    end
    
    subgraph "**决策循环**"
        THINK["**1. Think**<br/>分析当前状态"]
        PLAN["**2. Plan**<br/>规划下一步"]
        ACT["**3. Act**<br/>执行动作"]
        OBSERVE["**4. Observe**<br/>观察结果"]
    end
    
    USER --> EXECUTOR
    EXECUTOR --> AGENT
    AGENT --> LLM
    AGENT --> MEMORY
    EXECUTOR --> TOOLS
    
    EXECUTOR --> THINK
    THINK --> PLAN
    PLAN --> ACT
    ACT --> OBSERVE
    OBSERVE -.迭代.-> THINK
    OBSERVE -.完成.-> USER
    
    style USER fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style EXECUTOR fill:#fff3e0,stroke:#e65100,stroke-width:3px
    style AGENT fill:#f3e5f5,stroke:#4a148c,stroke-width:3px
    style TOOLS fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style THINK fill:#ffebee,stroke:#c62828,stroke-width:2px
```

### 2.2 核心接口

#### Agent 接口

```go
type Agent interface {
    // 规划下一步动作
    Plan(ctx context.Context, 
         intermediateSteps []schema.AgentStep, 
         inputs map[string]string, 
         options ...chains.ChainCallOption) ([]schema.AgentAction, *schema.AgentFinish, error)
    
    // 获取输入键
    GetInputKeys() []string
    
    // 获取输出键
    GetOutputKeys() []string
    
    // 获取可用工具
    GetTools() []tools.Tool
}
```

#### Tool 接口

```go
type Tool interface {
    // 工具名称
    Name() string
    
    // 工具描述（用于LLM理解）
    Description() string
    
    // 调用工具
    Call(ctx context.Context, input string) (string, error)
}
```

### 2.3 核心数据结构

#### AgentAction - 代理动作

```go
type AgentAction struct {
    Tool      string  // 要调用的工具名
    ToolInput string  // 工具输入参数
    Log       string  // 完整的思考日志
    ToolID    string  // 工具ID（用于并行调用）
}
```

#### AgentStep - 代理步骤

```go
type AgentStep struct {
    Action      AgentAction  // 执行的动作
    Observation string       // 观察到的结果
}
```

#### AgentFinish - 代理完成

```go
type AgentFinish struct {
    ReturnValues map[string]any  // 最终返回值
    Log          string           // 完整日志
}
```

## 3. Agent 执行流程

### 3.1 完整执行流程图

```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Executor** as **执行器**
    participant **Agent** as **代理**
    participant **LLM** as **语言模型**
    participant **Tool** as **工具**
    
    **User**->>**Executor**: 提交任务<br/>"北京天气如何？"
    activate **Executor**
    
    Note over **Executor**: MaxIterations = 5
    
    loop 迭代执行 (最多5次)
        **Executor**->>**Agent**: Plan(steps, inputs)
        activate **Agent**
        
        Note over **Agent**: 构建 agent_scratchpad<br/>（历史步骤）
        
        **Agent**->>**LLM**: 生成下一步动作<br/>Prompt + 工具列表 + 历史
        activate **LLM**
        
        **LLM**-->>**Agent**: "Action: search<br/>Action Input: 北京天气"
        deactivate **LLM**
        
        Note over **Agent**: 解析输出<br/>提取 Tool 和 Input
        
        **Agent**-->>**Executor**: AgentAction
        deactivate **Agent**
        
        **Executor**->>**Tool**: Call("北京天气")
        activate **Tool**
        
        **Tool**-->>**Executor**: "晴天，25°C"
        deactivate **Tool**
        
        Note over **Executor**: 添加到 steps<br/>Observation: "晴天，25°C"
        
        **Executor**->>**Agent**: Plan(updated steps, inputs)
        activate **Agent**
        
        **Agent**->>**LLM**: 再次推理<br/>（带上工具结果）
        activate **LLM**
        
        **LLM**-->>**Agent**: "Final Answer: 北京今天晴天，温度25°C"
        deactivate **LLM**
        
        **Agent**-->>**Executor**: AgentFinish
        deactivate **Agent**
        
        Note over **Executor**: 检测到 Finish<br/>退出循环
    end
    
    **Executor**-->>**User**: 返回最终答案
    deactivate **Executor**
```

### 3.2 伪代码表示

```go
func (e *Executor) Call(ctx context.Context, inputs map[string]any) (map[string]any, error) {
    steps := []AgentStep{}
    
    for i := 0; i < e.MaxIterations; i++ {
        // 1. Agent规划下一步
        actions, finish, err := e.Agent.Plan(ctx, steps, inputs)
        
        // 2. 如果完成，返回结果
        if finish != nil {
            return finish.ReturnValues, nil
        }
        
        // 3. 执行每个动作
        for _, action := range actions {
            // 找到对应工具
            tool := findTool(action.Tool)
            
            // 调用工具
            observation, err := tool.Call(ctx, action.ToolInput)
            
            // 记录步骤
            steps = append(steps, AgentStep{
                Action:      action,
                Observation: observation,
            })
        }
    }
    
    return nil, ErrNotFinished // 超过最大迭代次数
}
```

## 4. Agent 类型

### 4.1 Agent 类型对比图

```mermaid
graph TB
    subgraph "**Agent Types**"
        BASE["**Agent接口**<br/>基础抽象"]
        
        ONESHOT["**OneShotZeroAgent**<br/>MRKL代理<br/>ReAct范式"]
        
        OPENAI["**OpenAIFunctionsAgent**<br/>OpenAI函数调用<br/>原生Tool Use"]
        
        CONVERSATIONAL["**ConversationalAgent**<br/>对话代理<br/>带记忆的对话"]
    end
    
    BASE --> ONESHOT
    BASE --> OPENAI
    BASE --> CONVERSATIONAL
    
    ONESHOT -.适用于.-> GENERAL["**通用场景**<br/>搜索+计算等"]
    OPENAI -.适用于.-> STRUCTURED["**结构化输出**<br/>API调用、数据提取"]
    CONVERSATIONAL -.适用于.-> CHAT["**多轮对话**<br/>客服、助手"]
    
    style BASE fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style ONESHOT fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style OPENAI fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style CONVERSATIONAL fill:#fff3e0,stroke:#e65100,stroke-width:2px
```

### 4.2 OneShotZeroAgent (MRKL Agent)

**特点**：
- 基于 ReAct（Reasoning + Acting）模式
- 使用文本解析识别 Action 和 Action Input
- 适合通用 LLM（如 GPT-3.5/4）
- 需要遵循特定格式输出

**Prompt 模板**：
```
Answer the following questions as best you can. You have access to the following tools:

{tool_descriptions}

Use the following format:

Question: the input question you must answer
Thought: you should always think about what to do
Action: the action to take, should be one of [{tool_names}]
Action Input: the input to the action
Observation: the result of the action
... (this Thought/Action/Action Input/Observation can repeat N times)
Thought: I now know the final answer
Final Answer: the final answer to the original input question

Question: {input}
Thought: {agent_scratchpad}
```

**使用示例**：
```go
// 创建工具
searchTool := serpapi.New("api-key")
calcTool := calculator.New()

// 创建 MRKL Agent
agent := agents.NewOneShotAgent(
    llm,
    []tools.Tool{searchTool, calcTool},
)

// 创建执行器
executor := agents.NewExecutor(agent,
    agents.WithMaxIterations(5),
    agents.WithReturnIntermediateSteps(true),
)

// 执行任务
result, err := chains.Call(ctx, executor, map[string]any{
    "input": "SpaceX的创始人是谁？他今年多大？",
})
```

### 4.3 OpenAIFunctionsAgent

**特点**：
- 利用 OpenAI 的原生 Function Calling
- 更可靠的工具调用（结构化输出）
- 不需要文本解析
- 仅支持 OpenAI GPT-3.5-turbo/GPT-4

**使用示例**：
```go
// 工具会自动转换为函数定义
agent := agents.NewOpenAIFunctionsAgent(
    llm,
    []tools.Tool{searchTool, calcTool},
)

executor := agents.NewExecutor(agent)
result, err := chains.Call(ctx, executor, map[string]any{
    "input": "查询当前比特币价格",
})
```

**Function Calling 流程**：
```mermaid
sequenceDiagram
    participant **Agent** as **Agent**
    participant **OpenAI** as **OpenAI API**
    participant **Tool** as **Tool**
    
    **Agent**->>**OpenAI**: 消息 + 工具定义<br/>(functions参数)
    **OpenAI**-->>**Agent**: function_call:<br/>{name: "search", arguments: {...}}
    **Agent**->>**Tool**: Call(arguments)
    **Tool**-->>**Agent**: 结果
    **Agent**->>**OpenAI**: 消息 + 工具结果
    **OpenAI**-->>**Agent**: 最终答案
```

### 4.4 ConversationalAgent

**特点**：
- 专为对话场景优化
- 集成记忆管理
- 保持上下文连贯
- 适合客服、助手场景

**使用示例**：
```go
// 创建带记忆的对话代理
memory := memory.NewConversationBuffer()

agent := agents.NewConversationalAgent(
    llm,
    []tools.Tool{searchTool},
    agents.WithMemory(memory),
)

executor := agents.NewExecutor(agent)

// 多轮对话
chains.Call(ctx, executor, map[string]any{
    "input": "我想了解Go语言",
})

chains.Call(ctx, executor, map[string]any{
    "input": "它有什么优势？", // 能记住在讨论Go
})
```

## 5. 工具（Tools）系统

### 5.1 内置工具

| 工具 | 描述 | 包路径 | 用途 |
|------|------|--------|------|
| **Calculator** | 数学计算器 | `tools/calculator` | 数学运算 |
| **SerpAPI** | Google搜索 | `tools/serpapi` | 网络搜索 |
| **DuckDuckGo** | DuckDuckGo搜索 | `tools/duckduckgo` | 隐私搜索 |
| **Wikipedia** | 维基百科 | `tools/wikipedia` | 知识查询 |
| **SQLDatabase** | SQL数据库 | `tools/sqldatabase` | 数据库查询 |
| **WebScraper** | 网页抓取 | `tools/scraper` | 网页内容提取 |
| **Tavily Search** | AI搜索引擎 | `tools/tavily` | 深度搜索 |
| **Zapier** | Zapier集成 | `tools/zapier` | 自动化工作流 |

### 5.2 自定义工具

```go
// 定义工具结构
type WeatherTool struct{}

func (w *WeatherTool) Name() string {
    return "weather"
}

func (w *WeatherTool) Description() string {
    return "获取指定城市的天气信息。输入城市名称，返回天气描述。"
}

func (w *WeatherTool) Call(ctx context.Context, input string) (string, error) {
    // 调用天气API
    weather, err := fetchWeather(input)
    if err != nil {
        return "", err
    }
    
    return fmt.Sprintf("城市：%s，天气：%s，温度：%d°C", 
        input, weather.Condition, weather.Temperature), nil
}

// 使用自定义工具
weatherTool := &WeatherTool{}
agent := agents.NewOneShotAgent(llm, []tools.Tool{weatherTool})
```

### 5.3 工具开发指南

**好的工具描述**：
```go
// ✅ 好的描述
"搜索互联网以查找实时信息。输入应该是搜索查询字符串。返回搜索结果摘要。"

// ❌ 差的描述
"搜索工具"
```

**输入输出规范**：
- 输入：清晰的字符串参数
- 输出：格式化的字符串结果
- 错误：返回描述性错误信息

## 6. Executor 执行器

### 6.1 Executor 结构

```go
type Executor struct {
    Agent                   Agent              // 代理实例
    Memory                  schema.Memory      // 记忆
    CallbacksHandler        callbacks.Handler  // 回调处理
    ErrorHandler            *ParserErrorHandler // 错误处理
    MaxIterations           int                // 最大迭代次数
    ReturnIntermediateSteps bool               // 是否返回中间步骤
}
```

### 6.2 配置选项

```go
executor := agents.NewExecutor(agent,
    // 设置最大迭代次数（防止无限循环）
    agents.WithMaxIterations(10),
    
    // 返回中间步骤（用于调试）
    agents.WithReturnIntermediateSteps(true),
    
    // 设置记忆
    agents.WithMemory(memory.NewConversationBuffer()),
    
    // 设置回调（监控）
    agents.WithCallbackHandler(myCallback),
    
    // 错误处理器
    agents.WithParserErrorHandler(errorHandler),
)
```

### 6.3 错误处理

```go
// 自定义错误处理器
errorHandler := &agents.ParserErrorHandler{
    Formatter: func(errMsg string) string {
        return fmt.Sprintf("解析错误，请重试：%s", errMsg)
    },
}

executor := agents.NewExecutor(agent,
    agents.WithParserErrorHandler(errorHandler),
)
```

## 7. 实战案例

### 案例1：智能搜索助手

```go
// 任务：回答需要实时信息的问题
func main() {
    llm, _ := openai.New()
    
    // 创建工具
    search := serpapi.New(os.Getenv("SERPAPI_KEY"))
    calc := calculator.New()
    
    // 创建代理
    agent := agents.NewOneShotAgent(llm, []tools.Tool{search, calc})
    executor := agents.NewExecutor(agent, agents.WithMaxIterations(5))
    
    // 执行任务
    result, _ := chains.Call(ctx, executor, map[string]any{
        "input": "谁是2024年诺贝尔物理学奖得主？他们的主要贡献是什么？",
    })
    
    fmt.Println(result["output"])
}

// Agent思维链：
// Thought: 需要搜索2024年诺贝尔物理学奖信息
// Action: search
// Action Input: 2024年诺贝尔物理学奖得主
// Observation: 约翰·霍普菲尔德和杰弗里·辛顿...
// Thought: 已获得答案
// Final Answer: 2024年诺贝尔物理学奖授予约翰·霍普菲尔德和杰弗里·辛顿...
```

### 案例2：数据分析助手

```go
// 任务：查询数据库并分析
func main() {
    db, _ := sql.Open("postgres", connString)
    
    // 创建SQL工具
    sqlTool := sqldatabase.New(db)
    calcTool := calculator.New()
    
    agent := agents.NewOneShotAgent(llm, []tools.Tool{sqlTool, calcTool})
    executor := agents.NewExecutor(agent)
    
    result, _ := chains.Call(ctx, executor, map[string]any{
        "input": "统计上个月销售额，并计算环比增长率",
    })
}

// Agent执行流程：
// 1. 使用SQL工具查询上月销售额
// 2. 使用SQL工具查询上上月销售额
// 3. 使用Calculator计算增长率
// 4. 返回分析结果
```

### 案例3：多工具协作

```go
// 任务：复杂的信息收集和处理
func main() {
    // 工具集合
    search := serpapi.New(apiKey)
    scraper := scraper.New()
    calc := calculator.New()
    wiki := wikipedia.New()
    
    agent := agents.NewOneShotAgent(llm, []tools.Tool{
        search, scraper, calc, wiki,
    })
    
    executor := agents.NewExecutor(agent,
        agents.WithMaxIterations(10),
        agents.WithReturnIntermediateSteps(true),
    )
    
    result, _ := chains.Call(ctx, executor, map[string]any{
        "input": `分析特斯拉最新财报：
            1. 搜索特斯拉最新财报链接
            2. 抓取财报内容
            3. 提取关键数据
            4. 计算同比增长率`,
    })
    
    // 查看中间步骤
    steps := result["intermediateSteps"].([]schema.AgentStep)
    for i, step := range steps {
        fmt.Printf("步骤%d: %s\n", i+1, step.Action.Tool)
        fmt.Printf("输入: %s\n", step.Action.ToolInput)
        fmt.Printf("输出: %s\n\n", step.Observation)
    }
}
```

## 8. Agent vs Chain

### 对比表

| 特性 | **Chain** | **Agent** |
|------|-----------|-----------|
| **控制流** | 预定义、固定 | 动态、自主决策 |
| **适用场景** | 明确的处理流程 | 需要推理和规划 |
| **工具使用** | 提前配置 | 动态选择 |
| **灵活性** | 较低 | 高 |
| **可预测性** | 高 | 较低 |
| **成本** | 较低（LLM调用次数少） | 较高（迭代调用） |
| **复杂度** | 简单 | 复杂 |

### 选择指南

```mermaid
graph TD
    START["**选择Agent还是Chain？**"]
    
    Q1{"**流程是否<br/>固定？**"}
    Q2{"**需要<br/>动态决策？**"}
    Q3{"**有多个<br/>工具可选？**"}
    
    START --> Q1
    Q1 -->|是| RES1["**使用Chain**<br/>效率高、成本低"]
    Q1 -->|否| Q2
    
    Q2 -->|是| Q3
    Q2 -->|否| RES1
    
    Q3 -->|是| RES2["**使用Agent**<br/>灵活、智能"]
    Q3 -->|否| RES1
    
    style START fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style RES1 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES2 fill:#fff9c4,stroke:#f57f17,stroke-width:2px
```

**使用 Chain 的场景**：
- 文档问答（RetrievalQA）
- 文档摘要
- 简单的多步骤处理
- 成本敏感的应用

**使用 Agent 的场景**：
- 需要网络搜索
- 复杂的数据分析
- 多工具协作
- 开放式任务

## 9. 最佳实践

### 9.1 提示词优化

```go
// 为Agent提供清晰的系统指令
agent := agents.NewOneShotAgent(llm, tools,
    agents.WithSystemMessage(`你是一个专业的研究助手。
规则：
1. 优先使用搜索工具查找最新信息
2. 对数字计算使用计算器工具
3. 引用信息来源
4. 承认不确定性`),
)
```

### 9.2 工具设计原则

1. **单一职责**：每个工具只做一件事
2. **清晰描述**：让 LLM 理解何时使用
3. **容错处理**：优雅处理错误
4. **格式化输出**：返回结构化信息

### 9.3 性能优化

```go
// 1. 限制迭代次数
agents.WithMaxIterations(5)  // 防止无限循环

// 2. 使用流式输出（提升体验）
agents.WithCallbackHandler(streamingCallback)

// 3. 缓存常见查询
// 实现工具级别的缓存

// 4. 选择合适的模型
// GPT-4: 复杂推理
// GPT-3.5-turbo: 简单任务（成本低）
```

### 9.4 调试技巧

```go
// 1. 返回中间步骤
executor := agents.NewExecutor(agent,
    agents.WithReturnIntermediateSteps(true),
)

result, _ := chains.Call(ctx, executor, inputs)
steps := result["intermediateSteps"].([]schema.AgentStep)

for _, step := range steps {
    fmt.Printf("Tool: %s\n", step.Action.Tool)
    fmt.Printf("Input: %s\n", step.Action.ToolInput)
    fmt.Printf("Output: %s\n", step.Observation)
    fmt.Println("---")
}

// 2. 使用回调监控
type DebugCallback struct{}

func (c *DebugCallback) HandleAgentAction(ctx context.Context, action schema.AgentAction) {
    log.Printf("Action: %s, Input: %s", action.Tool, action.ToolInput)
}
```

## 10. 总结

Agents 模块是 LangChainGo 的高级抽象，提供了：

1. **自主决策能力**：Agent 能根据任务动态规划
2. **工具生态**：丰富的内置工具和易扩展接口
3. **多种Agent类型**：MRKL、OpenAI Functions、Conversational
4. **灵活的执行器**：支持迭代控制、错误处理、回调
5. **ReAct范式**：结合推理和行动的思维模式

通过 Agents，开发者可以：
- 构建需要实时信息的应用（搜索、数据查询）
- 实现复杂的自动化任务
- 创建智能助手和客服系统
- 组合多个工具完成开放式任务

Agents 是实现 **真正智能应用** 的关键，让 AI 不仅能"说"，还能"做"。

