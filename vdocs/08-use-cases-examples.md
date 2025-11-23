# LangChainGo 使用场景与实战案例

## 1. 概述

本文档展示 LangChainGo 在各种实际场景中的应用，包括完整的代码示例和最佳实践。

## 2. 使用场景分类

```mermaid
graph TB
    subgraph "**LangChainGo 应用场景**"
        QA["**问答系统**<br/>FAQ、客服、技术支持"]
        RAG["**RAG系统**<br/>知识库问答、文档分析"]
        AGENT["**智能代理**<br/>自动化任务、工具调用"]
        CHAT["**对话系统**<br/>聊天机器人、AI助手"]
        ANALYSIS["**数据分析**<br/>SQL查询、数据洞察"]
        CONTENT["**内容生成**<br/>文章、代码、摘要"]
    end
    
    style QA fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style RAG fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style AGENT fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style CHAT fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
```

## 3. 场景一：企业知识库问答系统

### 3.1 场景描述

**需求**：为公司内部文档建立智能问答系统，员工可以快速查询公司政策、操作手册等。

**特点**：
- 支持多种文档格式（PDF、Word、HTML）
- 多轮对话
- 引用来源
- 权限控制

### 3.2 完整实现

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/tmc/langchaingo/chains"
    "github.com/tmc/langchaingo/documentloaders"
    "github.com/tmc/langchaingo/embeddings"
    "github.com/tmc/langchaingo/llms/openai"
    "github.com/tmc/langchaingo/memory"
    "github.com/tmc/langchaingo/prompts"
    "github.com/tmc/langchaingo/schema"
    "github.com/tmc/langchaingo/textsplitter"
    "github.com/tmc/langchaingo/vectorstores"
    "github.com/tmc/langchaingo/vectorstores/pgvector"
)

type KnowledgeBaseQA struct {
    llm       llms.Model
    store     vectorstores.VectorStore
    retriever schema.Retriever
    chain     chains.Chain
    sessions  map[string]schema.Memory
}

func NewKnowledgeBaseQA() (*KnowledgeBaseQA, error) {
    ctx := context.Background()
    
    // 1. 初始化LLM
    llm, err := openai.New(openai.WithModel("gpt-4"))
    if err != nil {
        return nil, err
    }
    
    // 2. 创建Embedder
    embedder, err := embeddings.NewEmbedder(llm)
    if err != nil {
        return nil, err
    }
    
    // 3. 连接向量数据库（PostgreSQL + pgvector）
    pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
    if err != nil {
        return nil, err
    }
    
    store, err := pgvector.New(
        ctx,
        pgvector.WithConn(pool),
        pgvector.WithEmbedder(embedder),
        pgvector.WithCollectionName("company_docs"),
    )
    if err != nil {
        return nil, err
    }
    
    // 4. 创建检索器
    retriever := vectorstores.ToRetriever(store, 5)
    
    // 5. 创建自定义提示词
    template := `你是公司智能助手，根据公司文档回答员工问题。

规则：
1. 仅基于提供的文档回答
2. 如果文档中没有相关信息，明确告知
3. 引用文档来源
4. 保持专业和友好

相关文档：
{context}

历史对话：
{chat_history}

当前问题：{question}

回答：`
    
    prompt := prompts.NewPromptTemplate(
        template,
        []string{"context", "chat_history", "question"},
    )
    
    chain := chains.NewLLMChain(llm, prompt)
    
    return &KnowledgeBaseQA{
        llm:       llm,
        store:     store,
        retriever: retriever,
        chain:     chain,
        sessions:  make(map[string]schema.Memory),
    }, nil
}

// 索引文档
func (kb *KnowledgeBaseQA) IndexDocuments(docPaths []string) error {
    ctx := context.Background()
    
    for _, path := range docPaths {
        // 加载文档
        var loader documentloaders.Loader
        ext := filepath.Ext(path)
        
        switch ext {
        case ".pdf":
            loader = documentloaders.NewPDF(path)
        case ".txt", ".md":
            loader = documentloaders.NewText(path)
        case ".html":
            loader = documentloaders.NewHTML(path)
        default:
            log.Printf("Unsupported file type: %s", path)
            continue
        }
        
        docs, err := loader.Load(ctx)
        if err != nil {
            return err
        }
        
        // 分割文档
        splitter := textsplitter.NewRecursiveCharacter(
            textsplitter.WithChunkSize(1000),
            textsplitter.WithChunkOverlap(200),
        )
        
        chunks, err := splitter.SplitDocuments(docs)
        if err != nil {
            return err
        }
        
        // 添加元数据
        for i := range chunks {
            chunks[i].Metadata["source"] = path
            chunks[i].Metadata["indexed_at"] = time.Now().Format(time.RFC3339)
        }
        
        // 存储到向量数据库
        _, err = kb.store.AddDocuments(ctx, chunks)
        if err != nil {
            return err
        }
        
        log.Printf("Indexed: %s (%d chunks)", path, len(chunks))
    }
    
    return nil
}

// 查询
func (kb *KnowledgeBaseQA) Query(userID, question string) (string, []schema.Document, error) {
    ctx := context.Background()
    
    // 获取或创建会话记忆
    mem, exists := kb.sessions[userID]
    if !exists {
        mem = memory.NewConversationBufferWindow(5)
        kb.sessions[userID] = mem
    }
    
    // 检索相关文档
    docs, err := kb.retriever.GetRelevantDocuments(ctx, question)
    if err != nil {
        return "", nil, err
    }
    
    // 构建上下文
    context := ""
    for i, doc := range docs {
        context += fmt.Sprintf("文档%d（来源：%s）：\n%s\n\n", 
            i+1, doc.Metadata["source"], doc.PageContent)
    }
    
    // 加载历史
    history, _ := mem.LoadMemoryVariables(ctx, nil)
    chatHistory := history["history"].(string)
    
    // 调用链
    result, err := chains.Call(ctx, kb.chain, map[string]any{
        "context":      context,
        "chat_history": chatHistory,
        "question":     question,
    })
    if err != nil {
        return "", nil, err
    }
    
    answer := result["text"].(string)
    
    // 保存对话历史
    mem.SaveContext(ctx,
        map[string]any{"input": question},
        map[string]any{"output": answer},
    )
    
    return answer, docs, nil
}

func main() {
    // 初始化系统
    kb, err := NewKnowledgeBaseQA()
    if err != nil {
        log.Fatal(err)
    }
    
    // 索引文档（首次运行）
    docs := []string{
        "docs/employee_handbook.pdf",
        "docs/it_policy.pdf",
        "docs/security_guidelines.pdf",
    }
    
    err = kb.IndexDocuments(docs)
    if err != nil {
        log.Fatal(err)
    }
    
    // 模拟查询
    userID := "user123"
    
    // 第一个问题
    answer, sources, _ := kb.Query(userID, "公司的远程办公政策是什么？")
    fmt.Println("答案:", answer)
    fmt.Println("\n来源:")
    for _, doc := range sources {
        fmt.Printf("- %s (分数: %.2f)\n", doc.Metadata["source"], doc.Score)
    }
    
    // 第二个问题（带上下文）
    answer, _, _ = kb.Query(userID, "需要申请吗？")
    fmt.Println("\n答案:", answer)
}
```

## 4. 场景二：智能客服机器人

### 4.1 场景描述

**需求**：自动处理客户咨询，意图识别，FAQ回答，复杂问题转人工。

### 4.2 实现

```go
type CustomerServiceBot struct {
    llm          llms.Model
    faqRetriever schema.Retriever
    classifier   chains.Chain
}

func (bot *CustomerServiceBot) HandleMessage(sessionID, message string) string {
    ctx := context.Background()
    
    // 1. 意图分类
    intent, _ := bot.classifyIntent(ctx, message)
    
    switch intent {
    case "greeting":
        return "您好！有什么可以帮您的吗？"
        
    case "faq":
        // 从FAQ知识库检索
        docs, _ := bot.faqRetriever.GetRelevantDocuments(ctx, message)
        if len(docs) > 0 && docs[0].Score > 0.8 {
            return docs[0].PageContent
        }
        return "让我为您转接人工客服..."
        
    case "complaint":
        // 创建工单
        ticket := bot.createTicket(message)
        return fmt.Sprintf("已为您创建工单 #%s，我们会尽快处理", ticket)
        
    case "order_query":
        // 查询订单
        return bot.queryOrder(sessionID, message)
        
    default:
        return "抱歉，我没理解您的意思。请问您是想..."
    }
}

func (bot *CustomerServiceBot) classifyIntent(ctx context.Context, message string) (string, error) {
    prompt := `分类用户意图，从以下选项中选择一个：
- greeting（打招呼）
- faq（常见问题）
- complaint（投诉）
- order_query（订单查询）
- other（其他）

用户消息：{message}

意图：`
    
    template := prompts.NewPromptTemplate(prompt, []string{"message"})
    result, _ := chains.Run(ctx, chains.NewLLMChain(bot.llm, template), message)
    
    return strings.TrimSpace(result), nil
}
```

## 5. 场景三：代码助手

### 5.1 场景描述

**需求**：帮助开发者理解代码、生成代码、Debug。

### 5.2 实现

```go
type CodeAssistant struct {
    agent agents.Agent
}

func NewCodeAssistant(llm llms.Model) *CodeAssistant {
    // 创建工具
    tools := []tools.Tool{
        &SearchCodeTool{},      // 搜索代码库
        &ExecuteCodeTool{},     // 执行代码
        &LintCodeTool{},        // 代码检查
        &GenerateTestTool{},    // 生成测试
    }
    
    agent := agents.NewOneShotAgent(llm, tools,
        agents.WithSystemMessage(`你是一个专业的Go语言助手。
可用工具：
- search_code: 搜索代码库
- execute_code: 安全地执行代码片段
- lint_code: 检查代码质量
- generate_test: 生成单元测试

始终先分析问题，再选择合适的工具。`),
    )
    
    return &CodeAssistant{agent: agent}
}

// 自定义工具：搜索代码
type SearchCodeTool struct{}

func (t *SearchCodeTool) Name() string {
    return "search_code"
}

func (t *SearchCodeTool) Description() string {
    return "在代码库中搜索函数、类或代码片段。输入搜索关键词。"
}

func (t *SearchCodeTool) Call(ctx context.Context, input string) (string, error) {
    // 实现代码搜索逻辑（例如使用ripgrep）
    cmd := exec.CommandContext(ctx, "rg", "--json", input, ".")
    output, err := cmd.Output()
    if err != nil {
        return "", err
    }
    
    // 解析结果并格式化
    return formatSearchResults(output), nil
}

// 执行代码工具
type ExecuteCodeTool struct{}

func (t *ExecuteCodeTool) Call(ctx context.Context, input string) (string, error) {
    // 在沙箱环境中执行代码
    result, err := executeSafely(ctx, input)
    if err != nil {
        return fmt.Sprintf("执行错误：%v", err), nil
    }
    return result, nil
}

// 使用示例
func main() {
    llm, _ := openai.New()
    assistant := NewCodeAssistant(llm)
    
    executor := agents.NewExecutor(assistant.agent,
        agents.WithMaxIterations(10),
        agents.WithReturnIntermediateSteps(true),
    )
    
    // 复杂任务
    result, _ := chains.Call(ctx, executor, map[string]any{
        "input": `分析项目中所有的 HTTP handler，
                  找出没有错误处理的地方，
                  并生成改进建议`,
    })
    
    fmt.Println(result["output"])
    
    // 查看Agent的思考过程
    steps := result["intermediateSteps"].([]schema.AgentStep)
    for _, step := range steps {
        fmt.Printf("动作：%s\n", step.Action.Tool)
        fmt.Printf("输入：%s\n", step.Action.ToolInput)
        fmt.Printf("结果：%s\n\n", step.Observation)
    }
}
```

## 6. 场景四：数据分析助手

### 6.1 场景描述

**需求**：自然语言查询数据库，生成可视化，数据洞察。

### 6.2 实现

```go
type DataAnalyst struct {
    llm     llms.Model
    db      *sql.DB
    agent   agents.Agent
}

func NewDataAnalyst(llm llms.Model, db *sql.DB) *DataAnalyst {
    // SQL工具
    sqlTool := sqldatabase.New(db)
    
    // 自定义可视化工具
    visualizeTool := &VisualizeTool{db: db}
    
    // 创建Agent
    agent := agents.NewOneShotAgent(llm, []tools.Tool{
        sqlTool,
        visualizeTool,
        calculator.New(),
    })
    
    return &DataAnalyst{
        llm:   llm,
        db:    db,
        agent: agent,
    }
}

// 可视化工具
type VisualizeTool struct {
    db *sql.DB
}

func (t *VisualizeTool) Name() string {
    return "visualize"
}

func (t *VisualizeTool) Description() string {
    return "生成数据可视化图表。输入SQL查询，返回图表路径。支持：bar, line, pie"
}

func (t *VisualizeTool) Call(ctx context.Context, input string) (string, error) {
    // 解析输入（期望格式：type:bar|query:SELECT...）
    parts := strings.Split(input, "|")
    chartType := strings.TrimPrefix(parts[0], "type:")
    query := strings.TrimPrefix(parts[1], "query:")
    
    // 执行查询
    rows, err := t.db.QueryContext(ctx, query)
    if err != nil {
        return "", err
    }
    defer rows.Close()
    
    // 收集数据
    data := []map[string]interface{}{}
    // ... 读取rows ...
    
    // 生成图表（使用gonum/plot或其他库）
    chartPath := generateChart(chartType, data)
    
    return fmt.Sprintf("图表已生成：%s", chartPath), nil
}

// 使用示例
func main() {
    db, _ := sql.Open("postgres", connString)
    llm, _ := openai.New()
    
    analyst := NewDataAnalyst(llm, db)
    executor := agents.NewExecutor(analyst.agent)
    
    // 复杂分析任务
    result, _ := chains.Call(ctx, executor, map[string]any{
        "input": `分析过去三个月的销售数据：
                  1. 总销售额和增长率
                  2. 按产品类别的销售分布（饼图）
                  3. 每日销售趋势（折线图）
                  4. 找出销售额下降的产品`,
    })
    
    fmt.Println(result["output"])
}
```

## 7. 场景五：内容生成平台

### 7.1 场景描述

**需求**：批量生成博客文章、社交媒体内容、产品描述。

### 7.2 实现

```go
type ContentGenerator struct {
    llm    llms.Model
    chains map[string]chains.Chain
}

func NewContentGenerator(llm llms.Model) *ContentGenerator {
    gen := &ContentGenerator{
        llm:    llm,
        chains: make(map[string]chains.Chain),
    }
    
    // 博客文章生成链
    gen.chains["blog"] = gen.createBlogChain()
    
    // 产品描述生成链
    gen.chains["product"] = gen.createProductChain()
    
    // 社交媒体生成链
    gen.chains["social"] = gen.createSocialChain()
    
    return gen
}

func (g *ContentGenerator) createBlogChain() chains.Chain {
    // 1. 大纲生成
    outlinePrompt := prompts.NewPromptTemplate(
        "生成关于'{topic}'的博客文章大纲，包含引言、3-5个主要章节、结论",
        []string{"topic"},
    )
    outlineChain := chains.NewLLMChain(g.llm, outlinePrompt)
    outlineChain.OutputKey = "outline"
    
    // 2. 内容扩展
    contentPrompt := prompts.NewPromptTemplate(
        `基于以下大纲，写一篇详细的博客文章：

大纲：
{outline}

要求：
- 每个章节至少200字
- 使用Markdown格式
- 包含实例
- SEO友好

文章：`,
        []string{"outline"},
    )
    contentChain := chains.NewLLMChain(g.llm, contentPrompt)
    contentChain.OutputKey = "content"
    
    // 3. SEO优化
    seoPrompt := prompts.NewPromptTemplate(
        `为以下文章生成SEO元数据：

文章：
{content}

输出：
- 标题（60字符内）
- 描述（160字符内）
- 关键词（5个）
- URL slug`,
        []string{"content"},
    )
    seoChain := chains.NewLLMChain(g.llm, seoPrompt)
    seoChain.OutputKey = "seo"
    
    // 组合成顺序链
    seq, _ := chains.NewSequentialChain(
        []chains.Chain{outlineChain, contentChain, seoChain},
        []string{"topic"},
        []string{"outline", "content", "seo"},
    )
    
    return seq
}

// 批量生成
func (g *ContentGenerator) GenerateBatch(contentType string, topics []string) ([]map[string]any, error) {
    ctx := context.Background()
    chain := g.chains[contentType]
    
    // 准备输入
    inputs := make([]map[string]any, len(topics))
    for i, topic := range topics {
        inputs[i] = map[string]any{"topic": topic}
    }
    
    // 并行生成（最多5个并发）
    results, err := chains.Apply(ctx, chain, inputs, 5)
    if err != nil {
        return nil, err
    }
    
    return results, nil
}

// 使用示例
func main() {
    llm, _ := openai.New()
    generator := NewContentGenerator(llm)
    
    // 批量生成博客
    topics := []string{
        "Go语言并发编程最佳实践",
        "如何选择合适的NoSQL数据库",
        "微服务架构的10个关键决策",
    }
    
    results, _ := generator.GenerateBatch("blog", topics)
    
    for i, result := range results {
        fmt.Printf("=== 文章 %d: %s ===\n", i+1, topics[i])
        fmt.Println(result["content"])
        fmt.Println("\nSEO:")
        fmt.Println(result["seo"])
        fmt.Println("\n")
        
        // 保存到文件或数据库
        saveArticle(topics[i], result)
    }
}
```

## 8. 性能与成本优化

### 8.1 缓存策略

```go
import "github.com/tmc/langchaingo/llms/cache"

// LLM级缓存
cachedLLM, _ := cache.NewCache(llm, cache.InMemoryCache())

// 嵌入缓存
type CachedEmbedder struct {
    embedder embeddings.Embedder
    cache    *redis.Client
}

func (ce *CachedEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
    // 检查缓存
    key := fmt.Sprintf("emb:%s", hash(text))
    if cached, err := ce.cache.Get(ctx, key).Result(); err == nil {
        return deserialize(cached), nil
    }
    
    // 生成并缓存
    vec, err := ce.embedder.EmbedQuery(ctx, text)
    if err == nil {
        ce.cache.Set(ctx, key, serialize(vec), 24*time.Hour)
    }
    return vec, err
}
```

### 8.2 批处理

```go
// 批量处理文档
const batchSize = 50

for i := 0; i < len(docs); i += batchSize {
    end := min(i+batchSize, len(docs))
    batch := docs[i:end]
    
    store.AddDocuments(ctx, batch)
    
    // 避免限流
    time.Sleep(time.Second)
}
```

### 8.3 模型选择

```go
// 根据任务复杂度选择模型
func getOptimalLLM(taskComplexity string) llms.Model {
    switch taskComplexity {
    case "simple":
        // 简单任务用便宜模型
        return openai.New(openai.WithModel("gpt-3.5-turbo"))
    case "complex":
        // 复杂任务用强大模型
        return openai.New(openai.WithModel("gpt-4"))
    case "reasoning":
        // 推理任务用 o1
        return openai.New(openai.WithModel("o1-preview"))
    default:
        return openai.New(openai.WithModel("gpt-3.5-turbo"))
    }
}
```

## 9. 生产部署建议

### 9.1 错误处理和重试

```go
import "github.com/cenkalti/backoff/v4"

func callWithRetry(fn func() error) error {
    operation := func() error {
        return fn()
    }
    
    exponentialBackoff := backoff.NewExponentialBackOff()
    exponentialBackoff.MaxElapsedTime = 2 * time.Minute
    
    return backoff.Retry(operation, exponentialBackoff)
}

// 使用
err := callWithRetry(func() error {
    _, err := llm.GenerateContent(ctx, messages)
    return err
})
```

### 9.2 监控和日志

```go
type MonitoredChain struct {
    chain  chains.Chain
    logger *log.Logger
    metric *prometheus.CounterVec
}

func (m *MonitoredChain) Call(ctx context.Context, inputs map[string]any, options ...chains.ChainCallOption) (map[string]any, error) {
    start := time.Now()
    
    m.logger.Printf("Chain call started: %+v", inputs)
    
    result, err := m.chain.Call(ctx, inputs, options...)
    
    duration := time.Since(start)
    
    if err != nil {
        m.logger.Printf("Chain call failed: %v (duration: %v)", err, duration)
        m.metric.WithLabelValues("error").Inc()
    } else {
        m.logger.Printf("Chain call succeeded (duration: %v)", duration)
        m.metric.WithLabelValues("success").Inc()
    }
    
    return result, err
}
```

### 9.3 限流

```go
import "golang.org/x/time/rate"

type RateLimitedLLM struct {
    llm     llms.Model
    limiter *rate.Limiter
}

func (rl *RateLimitedLLM) GenerateContent(ctx context.Context, messages []llms.MessageContent, options ...llms.CallOption) (*llms.ContentResponse, error) {
    // 等待令牌
    if err := rl.limiter.Wait(ctx); err != nil {
        return nil, err
    }
    
    return rl.llm.GenerateContent(ctx, messages, options...)
}

// 创建：每秒10个请求
rlLLM := &RateLimitedLLM{
    llm:     baseLLM,
    limiter: rate.NewLimiter(rate.Every(100*time.Millisecond), 10),
}
```

## 10. 总结

LangChainGo 适用于多种场景：

1. **知识库问答**：企业文档、技术支持
2. **智能客服**：FAQ、意图识别、工单管理
3. **代码助手**：代码理解、生成、审查
4. **数据分析**：自然语言查询、可视化
5. **内容生成**：文章、产品描述、营销文案

关键要素：
- **模块化设计**：根据需求组合不同模块
- **成本优化**：缓存、批处理、模型选择
- **生产就绪**：错误处理、监控、限流

通过合理架构和优化，可以构建高效、可靠的 AI 应用。

