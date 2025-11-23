# LangChainGo Memory 与存储模块详解

## 1. Memory 模块概述

Memory（记忆）模块负责管理对话历史和上下文，使 LLM 应用能够进行有状态的多轮对话。不同的记忆策略适用于不同的场景，从简单的缓冲到复杂的摘要和向量检索。

### 核心功能

- **对话历史管理**：保存和检索对话记录
- **上下文窗口管理**：控制发送给 LLM 的上下文大小
- **多种记忆策略**：Buffer、Summary、Vector等
- **持久化支持**：数据库、文件等多种存储后端

## 2. Memory 核心接口

### 2.1 Memory 接口定义

```go
type Memory interface {
    // 返回记忆变量的键名列表
    MemoryVariables(context.Context) []string
    
    // 加载记忆变量的值
    LoadMemoryVariables(context.Context, map[string]any) (map[string]any, error)
    
    // 保存对话上下文
    SaveContext(context.Context, map[string]any, map[string]any) error
    
    // 清空记忆
    Clear(context.Context) error
}
```

### 2.2 ChatMessageHistory 接口

```go
type ChatMessageHistory interface {
    // 获取所有消息
    Messages(context.Context) ([]llms.ChatMessage, error)
    
    // 添加用户消息
    AddUserMessage(context.Context, string) error
    
    // 添加AI消息
    AddAIMessage(context.Context, string) error
    
    // 添加消息
    AddMessage(context.Context, llms.ChatMessage) error
    
    // 清空历史
    Clear(context.Context) error
}
```

## 3. Memory 类型架构

### Memory 类型分类图

```mermaid
graph TB
    subgraph "**Memory Types**"
        BASE["**Memory接口**<br/>统一抽象"]
        
        SIMPLE["**SimpleMemory**<br/>无记忆<br/>空实现"]
        
        BUFFER["**ConversationBuffer**<br/>完整缓冲<br/>保存所有对话"]
        
        WINDOW["**ConversationBufferWindow**<br/>窗口缓冲<br/>保留最近K轮"]
        
        TOKEN["**ConversationTokenBuffer**<br/>Token缓冲<br/>按Token数限制"]
        
        SUMMARY["**ConversationSummary**<br/>摘要记忆<br/>LLM生成摘要"]
        
        VECTOR["**VectorStoreMemory**<br/>向量记忆<br/>语义检索历史"]
        
        ZEP["**ZepMemory**<br/>Zep集成<br/>长期记忆服务"]
    end
    
    subgraph "**Storage Backends**"
        SQLITE["**SQLite**<br/>本地文件存储"]
        POSTGRES["**PostgreSQL**<br/>关系数据库"]
        REDIS["**Redis**<br/>缓存存储"]
        MONGO["**MongoDB**<br/>文档数据库"]
    end
    
    BASE --> SIMPLE
    BASE --> BUFFER
    BASE --> WINDOW
    BASE --> TOKEN
    BASE --> SUMMARY
    BASE --> VECTOR
    BASE --> ZEP
    
    BUFFER -.持久化.-> SQLITE
    BUFFER -.持久化.-> POSTGRES
    BUFFER -.持久化.-> REDIS
    BUFFER -.持久化.-> MONGO
    
    style BASE fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style BUFFER fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style SUMMARY fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style VECTOR fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
```

## 4. Memory 类型详解

### 4.1 SimpleMemory - 无记忆

**特点**：空实现，不保存任何历史

**使用场景**：无状态的单次查询

```go
memory := memory.NewSimple()

// 所有操作都是空操作
memory.SaveContext(ctx, inputs, outputs) // 不保存
vars, _ := memory.LoadMemoryVariables(ctx, inputs) // 返回空
```

### 4.2 ConversationBuffer - 完整缓冲

**特点**：
- 保存所有对话历史
- 最简单的记忆类型
- 随对话增长，上下文会越来越长

**使用示例**：
```go
// 创建缓冲记忆
memory := memory.NewConversationBuffer()

// 保存对话
memory.SaveContext(ctx, 
    map[string]any{"input": "你好"},
    map[string]any{"output": "你好！有什么可以帮你的？"},
)

// 加载历史
history, _ := memory.LoadMemoryVariables(ctx, nil)
fmt.Println(history["history"])
// 输出：Human: 你好\nAI: 你好！有什么可以帮你的？
```

**数据流图**：
```mermaid
sequenceDiagram
    participant **App** as **应用**
    participant **Memory** as **ConversationBuffer**
    participant **Storage** as **内存存储**
    
    **App**->>**Memory**: SaveContext(input, output)
    **Memory**->>**Storage**: Append消息
    
    **App**->>**Memory**: LoadMemoryVariables()
    **Memory**->>**Storage**: 获取所有消息
    **Storage**-->>**Memory**: 完整历史
    **Memory**-->>**App**: {history: "..."}
```

### 4.3 ConversationBufferWindow - 窗口缓冲

**特点**：
- 只保留最近 K 轮对话
- 控制上下文大小
- 适合长对话

**使用示例**：
```go
// 只保留最近3轮对话
memory := memory.NewConversationWindowBuffer(3)

// 保存多轮对话
for i := 1; i <= 5; i++ {
    memory.SaveContext(ctx,
        map[string]any{"input": fmt.Sprintf("问题%d", i)},
        map[string]any{"output": fmt.Sprintf("回答%d", i)},
    )
}

// 只会加载最后3轮
history, _ := memory.LoadMemoryVariables(ctx, nil)
// 只包含：问题3、回答3、问题4、回答4、问题5、回答5
```

**窗口示意图**：
```mermaid
graph LR
    subgraph "**完整对话历史**"
        M1["**轮次1**"] 
        M2["**轮次2**"]
        M3["**轮次3**"]
        M4["**轮次4**"]
        M5["**轮次5**"]
    end
    
    subgraph "**窗口(K=3)**"
        W3["**轮次3**"]
        W4["**轮次4**"]
        W5["**轮次5**"]
    end
    
    M1 -.丢弃.-> X1[❌]
    M2 -.丢弃.-> X2[❌]
    M3 --> W3
    M4 --> W4
    M5 --> W5
    
    style W3 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style W4 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style W5 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 4.4 ConversationTokenBuffer - Token 缓冲

**特点**：
- 按 Token 数量限制历史
- 更精确的上下文控制
- 避免超出模型限制

**使用示例**：
```go
// 限制为2000个token
memory := memory.NewConversationTokenBuffer(llm, 2000)

// 自动根据token数截断历史
memory.SaveContext(ctx, inputs, outputs)

// 加载时确保不超过token限制
history, _ := memory.LoadMemoryVariables(ctx, nil)
```

### 4.5 ConversationSummary - 摘要记忆

**特点**：
- 使用 LLM 生成对话摘要
- 压缩长对话历史
- 保留关键信息

**使用示例**：
```go
// 创建摘要记忆
memory := memory.NewConversationSummary(llm)

// 保存对话（内部自动生成摘要）
memory.SaveContext(ctx,
    map[string]any{"input": "用户的长篇提问..."},
    map[string]any{"output": "AI的详细回答..."},
)

// 加载时返回摘要而非完整历史
summary, _ := memory.LoadMemoryVariables(ctx, nil)
fmt.Println(summary["history"])
// 输出：之前的对话摘要：用户询问了X，AI回答了Y...
```

**摘要生成流程**：
```mermaid
sequenceDiagram
    participant **App** as **应用**
    participant **Memory** as **SummaryMemory**
    participant **LLM** as **语言模型**
    
    loop 每N轮对话
        **App**->>**Memory**: SaveContext
        **Memory**->>**Memory**: 累积消息
        
        alt 消息数 >= 阈值
            **Memory**->>**LLM**: 生成摘要Prompt<br/>+ 历史对话
            **LLM**-->>**Memory**: 摘要文本
            **Memory**->>**Memory**: 替换历史为摘要
        end
    end
    
    **App**->>**Memory**: LoadMemoryVariables
    **Memory**-->>**App**: 返回摘要
```

### 4.6 VectorStoreMemory - 向量记忆

**特点**：
- 将对话存入向量数据库
- 基于语义检索相关历史
- 适合长期记忆和知识库

**使用示例**：
```go
// 创建向量存储
store, _ := chroma.New(/* ... */)

// 创建向量记忆
memory := memory.NewVectorStoreMemory(
    store,
    embedder,
    5, // 检索最相关的5条历史
)

// 保存会自动向量化
memory.SaveContext(ctx,
    map[string]any{"input": "什么是Go语言？"},
    map[string]any{"output": "Go是一门编程语言..."},
)

// 加载时基于语义相似度检索
history, _ := memory.LoadMemoryVariables(ctx, 
    map[string]any{"input": "Go有什么特点？"},
)
// 自动检索与"Go特点"相关的历史对话
```

### 4.7 ZepMemory - Zep 集成

**特点**：
- 集成 Zep 长期记忆服务
- 支持复杂的记忆管理
- 包含摘要、实体提取、时间感知

```go
import "github.com/getzep/zep-go"

// 创建 Zep 客户端
zepClient := zep.NewClient("http://localhost:8000", "api-key")

// 创建 Zep 记忆
memory := memory.NewZep(zepClient, "session-123")

// 使用与其他记忆类型相同
chain := chains.NewConversation(llm, memory)
```

## 5. 持久化存储

### 5.1 SQLite 持久化

```go
import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

// 打开数据库
db, _ := sql.Open("sqlite3", "./conversation.db")

// 创建持久化的消息历史
history := memory.NewChatMessageHistory(
    memory.WithSQLite(db, "session-123"),
)

// 创建记忆
memory := memory.NewConversationBuffer(
    memory.WithChatHistory(history),
)
```

### 5.2 PostgreSQL 持久化

```go
import (
    "github.com/jackc/pgx/v5/pgxpool"
)

// 连接PostgreSQL
pool, _ := pgxpool.New(ctx, connString)

// 创建持久化历史
history := memory.NewChatMessageHistory(
    memory.WithPostgreSQL(pool, "session-123"),
)

memory := memory.NewConversationBuffer(
    memory.WithChatHistory(history),
)
```

### 5.3 Redis 持久化

```go
// 适合分布式应用
history := memory.NewChatMessageHistory(
    memory.WithRedis(redisClient, "session:123"),
)
```

### 5.4 MongoDB 持久化

```go
// 文档存储
history := memory.NewChatMessageHistory(
    memory.WithMongoDB(mongoClient, "chatdb", "session-123"),
)
```

## 6. Memory 使用模式

### 6.1 与 Chain 集成

```go
// 创建记忆
memory := memory.NewConversationBuffer()

// 创建带记忆的链
chain := chains.NewConversation(llm, memory)

// 多轮对话
chains.Run(ctx, chain, "你好")
chains.Run(ctx, chain, "我的名字是Alice")
chains.Run(ctx, chain, "我叫什么名字？") // 能记住是Alice
```

### 6.2 与 Agent 集成

```go
memory := memory.NewConversationBuffer()

agent := agents.NewConversationalAgent(
    llm,
    tools,
    agents.WithMemory(memory),
)

executor := agents.NewExecutor(agent)

// Agent 也能记住对话历史
chains.Call(ctx, executor, map[string]any{"input": "查询天气"})
chains.Call(ctx, executor, map[string]any{"input": "再查下明天的"}) // 记得在查天气
```

### 6.3 手动管理记忆

```go
memory := memory.NewConversationBuffer()

// 手动保存
memory.SaveContext(ctx,
    map[string]any{"input": "用户输入"},
    map[string]any{"output": "AI输出"},
)

// 手动加载
history, _ := memory.LoadMemoryVariables(ctx, nil)

// 手动清空
memory.Clear(ctx)
```

## 7. Memory 选择指南

### 选择决策树

```mermaid
graph TD
    START["**选择Memory类型**"]
    
    Q1{"**需要记忆吗？**"}
    Q2{"**对话有多长？**"}
    Q3{"**关注最近还是相关？**"}
    Q4{"**可以用LLM生成摘要吗？**"}
    
    START --> Q1
    Q1 -->|否| RES1["**SimpleMemory**<br/>无记忆"]
    Q1 -->|是| Q2
    
    Q2 -->|短| RES2["**ConversationBuffer**<br/>完整缓冲"]
    Q2 -->|中| Q3
    Q2 -->|长| Q4
    
    Q3 -->|最近| RES3["**ConversationBufferWindow**<br/>窗口缓冲"]
    Q3 -->|相关| RES4["**VectorStoreMemory**<br/>向量记忆"]
    
    Q4 -->|是| RES5["**ConversationSummary**<br/>摘要记忆"]
    Q4 -->|否| RES6["**ConversationTokenBuffer**<br/>Token缓冲"]
    
    style START fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style RES1 fill:#f5f5f5,stroke:#757575,stroke-width:1px
    style RES2 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES3 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style RES4 fill:#fff9c4,stroke:#f57f17,stroke-width:2px
    style RES5 fill:#fff9c4,stroke:#f57f17,stroke-width:2px
    style RES6 fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 场景对照表

| 场景 | 推荐类型 | 原因 |
|------|---------|------|
| **客服聊天（短会话）** | ConversationBuffer | 简单，保留完整上下文 |
| **长对话（100+轮）** | ConversationBufferWindow | 控制上下文窗口 |
| **技术支持（需要回溯）** | VectorStoreMemory | 语义检索历史问题 |
| **AI助手（连续对话）** | ConversationSummary | 压缩长期对话 |
| **严格Token限制** | ConversationTokenBuffer | 精确控制Token |
| **分布式应用** | Buffer + Redis | 跨实例共享状态 |
| **企业应用（审计）** | Buffer + PostgreSQL | 持久化+可查询 |

## 8. 实战案例

### 案例1：多会话管理

```go
// 为每个用户创建独立会话
type SessionManager struct {
    sessions map[string]schema.Memory
    mu       sync.RWMutex
}

func (sm *SessionManager) GetMemory(sessionID string) schema.Memory {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    
    if mem, exists := sm.sessions[sessionID]; exists {
        return mem
    }
    
    // 创建新会话（持久化到数据库）
    history := memory.NewChatMessageHistory(
        memory.WithPostgreSQL(db, sessionID),
    )
    mem := memory.NewConversationBufferWindow(10,
        memory.WithChatHistory(history),
    )
    
    sm.sessions[sessionID] = mem
    return mem
}

// 使用
func handleChat(userID string, message string) string {
    mem := sessionManager.GetMemory(userID)
    chain := chains.NewConversation(llm, mem)
    result, _ := chains.Run(ctx, chain, message)
    return result
}
```

### 案例2：混合记忆策略

```go
// 短期记忆：窗口缓冲（最近5轮）
shortTerm := memory.NewConversationBufferWindow(5)

// 长期记忆：向量存储（语义检索）
longTerm := memory.NewVectorStoreMemory(vectorStore, embedder, 3)

// 自定义记忆组合
type HybridMemory struct {
    short schema.Memory
    long  schema.Memory
}

func (h *HybridMemory) LoadMemoryVariables(ctx context.Context, inputs map[string]any) (map[string]any, error) {
    // 加载短期记忆
    shortVars, _ := h.short.LoadMemoryVariables(ctx, inputs)
    
    // 加载长期记忆
    longVars, _ := h.long.LoadMemoryVariables(ctx, inputs)
    
    // 合并
    return map[string]any{
        "history": shortVars["history"],
        "context": longVars["history"],
    }, nil
}

func (h *HybridMemory) SaveContext(ctx context.Context, inputs, outputs map[string]any) error {
    // 同时保存到两处
    h.short.SaveContext(ctx, inputs, outputs)
    h.long.SaveContext(ctx, inputs, outputs)
    return nil
}
```

### 案例3：智能摘要触发

```go
type SmartSummaryMemory struct {
    buffer    *memory.ConversationBuffer
    llm       llms.Model
    threshold int // Token阈值
}

func (m *SmartSummaryMemory) SaveContext(ctx context.Context, inputs, outputs map[string]any) error {
    // 保存到缓冲
    m.buffer.SaveContext(ctx, inputs, outputs)
    
    // 检查Token数
    history, _ := m.buffer.LoadMemoryVariables(ctx, nil)
    tokenCount := countTokens(history["history"].(string))
    
    if tokenCount > m.threshold {
        // 生成摘要
        summary, _ := generateSummary(ctx, m.llm, history["history"].(string))
        
        // 替换历史为摘要
        m.buffer.Clear(ctx)
        m.buffer.SaveContext(ctx,
            map[string]any{"input": ""},
            map[string]any{"output": fmt.Sprintf("之前对话摘要：%s", summary)},
        )
    }
    
    return nil
}
```

## 9. 最佳实践

### 9.1 内存管理

```go
// 定期清理过期会话
func cleanupExpiredSessions() {
    for sessionID, lastAccess := range sessions {
        if time.Since(lastAccess) > 24*time.Hour {
            memory.Clear(ctx)
            delete(sessions, sessionID)
        }
    }
}
```

### 9.2 错误处理

```go
mem := memory.NewConversationBuffer()

if err := mem.SaveContext(ctx, inputs, outputs); err != nil {
    log.Printf("Failed to save context: %v", err)
    // 降级策略：使用无记忆模式
    mem = memory.NewSimple()
}
```

### 9.3 性能优化

```go
// 1. 使用Redis缓存热点会话
// 2. 异步保存记忆
go func() {
    mem.SaveContext(ctx, inputs, outputs)
}()

// 3. 批量加载
// 对于向量记忆，批量嵌入多条消息
```

### 9.4 隐私和安全

```go
// 敏感信息脱敏
func sanitize(text string) string {
    // 移除手机号、邮箱等
    return redactPII(text)
}

// 保存前脱敏
sanitizedInput := sanitize(input)
mem.SaveContext(ctx,
    map[string]any{"input": sanitizedInput},
    map[string]any{"output": output},
)
```

## 10. 总结

Memory 模块是实现有状态对话的关键，提供了：

1. **多种策略**：从简单缓冲到智能摘要
2. **灵活配置**：窗口大小、Token限制可调
3. **持久化支持**：SQLite、PostgreSQL、Redis、MongoDB
4. **易于集成**：与 Chain 和 Agent 无缝配合
5. **扩展性强**：自定义记忆策略

通过合理选择和配置 Memory 类型，可以：
- 构建流畅的多轮对话
- 控制 LLM 成本（管理上下文大小）
- 实现长期记忆和知识积累
- 支持多用户并发会话

Memory 是从"一次性问答"到"持续对话"的桥梁。

