# LangChainGo 数据处理模块详解

本文档涵盖 DocumentLoaders（文档加载）、TextSplitter（文本分割）、Prompts（提示词）和 OutputParser（输出解析）四个辅助模块。

## 第一部分：DocumentLoaders 文档加载器

### 1.1 概述

DocumentLoaders 负责从各种数据源加载文档，转换为统一的 `schema.Document` 格式，供后续处理使用。

### 1.2 DocumentLoader 接口

```go
type Loader interface {
    // 加载文档
    Load(ctx context.Context) ([]schema.Document, error)
    
    // 懒加载（迭代器模式）
    LoadAndSplit(ctx context.Context, splitter TextSplitter) ([]schema.Document, error)
}
```

### 1.3 支持的文档类型

```mermaid
graph LR
    subgraph "**Document Loaders**"
        TEXT["**Text**<br/>.txt文件"]
        PDF["**PDF**<br/>PDF文档"]
        HTML["**HTML**<br/>网页"]
        CSV["**CSV**<br/>表格数据"]
        NOTION["**Notion**<br/>笔记平台"]
        DIRECTORY["**Directory**<br/>批量加载"]
        ASSEMBLYAI["**AssemblyAI**<br/>音频转录"]
    end
    
    OUTPUT["**schema.Document**<br/>统一格式"]
    
    TEXT --> OUTPUT
    PDF --> OUTPUT
    HTML --> OUTPUT
    CSV --> OUTPUT
    NOTION --> OUTPUT
    DIRECTORY --> OUTPUT
    ASSEMBLYAI --> OUTPUT
    
    style OUTPUT fill:#ffcdd2,stroke:#b71c1c,stroke-width:3px
```

### 1.4 使用示例

#### 文本文件加载

```go
import "github.com/tmc/langchaingo/documentloaders"

loader := documentloaders.NewText("document.txt")
docs, err := loader.Load(ctx)

// 输出
for _, doc := range docs {
    fmt.Println(doc.PageContent)
    fmt.Println(doc.Metadata) // {"source": "document.txt"}
}
```

#### PDF 文档加载

```go
loader := documentloaders.NewPDF("report.pdf")
docs, err := loader.Load(ctx)

// 每页一个 Document
for i, doc := range docs {
    fmt.Printf("Page %d: %s\n", i+1, doc.PageContent)
}
```

#### HTML 网页加载

```go
loader := documentloaders.NewHTML("https://example.com/article")
docs, err := loader.Load(ctx)

// 自动提取正文，移除HTML标签
fmt.Println(docs[0].PageContent)
```

#### CSV 表格加载

```go
loader := documentloaders.NewCSV("data.csv")
docs, err := loader.Load(ctx)

// 每行一个 Document
for _, doc := range docs {
    fmt.Println(doc.Metadata["row"]) // 行号
    fmt.Println(doc.PageContent)     // 行内容
}
```

#### 批量目录加载

```go
loader := documentloaders.NewDirectory(
    "./docs",
    ".txt", // 只加载.txt文件
)
docs, err := loader.Load(ctx)

// 递归加载目录下所有匹配文件
for _, doc := range docs {
    fmt.Println(doc.Metadata["source"])
}
```

#### AssemblyAI 音频转录

```go
import "github.com/tmc/langchaingo/documentloaders"

loader := documentloaders.NewAssemblyAI(
    "audio.mp3",
    assemblyai.WithAPIKey(os.Getenv("ASSEMBLYAI_API_KEY")),
)

docs, err := loader.Load(ctx)
// 返回转录文本
```

## 第二部分：TextSplitter 文本分割器

### 2.1 概述

TextSplitter 将长文档分割成适合 LLM 处理的小块（Chunks），是 RAG 系统的关键组件。

### 2.2 为什么需要分割？

1. **LLM Token 限制**：大多数模型有输入长度限制
2. **提高检索精度**：小块更容易匹配查询
3. **降低成本**：只发送相关部分给 LLM
4. **保留上下文**：通过 Overlap 保持连贯性

### 2.3 TextSplitter 接口

```go
type TextSplitter interface {
    // 分割文本
    SplitText(text string) ([]string, error)
    
    // 分割文档
    SplitDocuments(documents []schema.Document) ([]schema.Document, error)
}
```

### 2.4 分割器类型

```mermaid
graph TB
    subgraph "**Text Splitters**"
        BASE["**TextSplitter接口**"]
        
        CHAR["**CharacterTextSplitter**<br/>按字符数分割<br/>简单直接"]
        
        RECURSIVE["**RecursiveCharacterTextSplitter**<br/>递归分割<br/>保留语义（推荐）"]
        
        TOKEN["**TokenTextSplitter**<br/>按Token数分割<br/>精确控制"]
        
        CODE["**CodeTextSplitter**<br/>按代码结构分割<br/>支持多语言"]
        
        MARKDOWN["**MarkdownTextSplitter**<br/>按Markdown结构<br/>保留层级"]
    end
    
    BASE --> CHAR
    BASE --> RECURSIVE
    BASE --> TOKEN
    BASE --> CODE
    BASE --> MARKDOWN
    
    style BASE fill:#ffcdd2,stroke:#b71c1c,stroke-width:3px
    style RECURSIVE fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 2.5 RecursiveCharacterTextSplitter（推荐）

**特点**：
- 智能分割：先按段落，再按句子，最后按字符
- 保留语义完整性
- 大多数场景的最佳选择

```go
import "github.com/tmc/langchaingo/textsplitter"

splitter := textsplitter.NewRecursiveCharacter(
    textsplitter.WithChunkSize(1000),     // 目标块大小
    textsplitter.WithChunkOverlap(200),   // 重叠部分
    textsplitter.WithSeparators([]string{
        "\n\n",  // 优先按双换行（段落）
        "\n",    // 其次按单换行
        "。",    // 然后按句号
        " ",     // 最后按空格
    }),
)

chunks, err := splitter.SplitText(longText)
```

**分割示例**：

```
原始文本（2500字符）：
---
第一段内容（500字符）...
第二段内容（800字符）...
第三段内容（600字符）...
第四段内容（600字符）...
---

分割结果（ChunkSize=1000, Overlap=200）：
Chunk 1: 第一段 + 第二段前部分（1000字符）
Chunk 2: 第二段后200字符 + 第三段（1000字符）← 200字符重叠
Chunk 3: 第三段后200字符 + 第四段（800字符）
```

### 2.6 TokenTextSplitter

**特点**：
- 按 Token 数量分割（而非字符）
- 精确控制 LLM 输入
- 避免超出模型限制

```go
splitter := textsplitter.NewTokenSplitter(
    textsplitter.WithChunkSize(500),    // 500个token
    textsplitter.WithChunkOverlap(50),
    textsplitter.WithModelName("gpt-4"), // 使用对应的tokenizer
)

chunks, err := splitter.SplitText(text)
```

### 2.7 CodeTextSplitter

**特点**：
- 识别代码结构（函数、类等）
- 保持代码完整性
- 支持多种语言

```go
splitter := textsplitter.NewCode(
    textsplitter.WithLanguage(textsplitter.Go),
    textsplitter.WithChunkSize(500),
)

chunks, err := splitter.SplitText(goSourceCode)

// 支持的语言
textsplitter.Go
textsplitter.Python
textsplitter.JavaScript
textsplitter.Java
textsplitter.Rust
// ...
```

### 2.8 MarkdownTextSplitter

```go
splitter := textsplitter.NewMarkdown(
    textsplitter.WithChunkSize(1000),
)

chunks, err := splitter.SplitText(markdownDoc)
// 保留Markdown结构（标题、列表等）
```

### 2.9 分割策略对比

| 分割器 | 适用场景 | 优点 | 缺点 |
|--------|---------|------|------|
| **RecursiveCharacter** | 通用文本 | 智能、保留语义 | - |
| **Character** | 简单文本 | 快速 | 可能破坏语义 |
| **Token** | 严格控制成本 | 精确Token数 | 需要tokenizer |
| **Code** | 代码文档 | 保留代码结构 | 仅适用代码 |
| **Markdown** | Markdown文档 | 保留格式 | 仅适用Markdown |

### 2.10 分割最佳实践

```go
// 1. 根据模型选择chunk大小
var chunkSizeByModel = map[string]int{
    "gpt-3.5-turbo": 1000,
    "gpt-4":         2000,
    "claude-2":      4000,
}

// 2. 设置适当的overlap（通常10-20%）
chunkSize := 1000
overlap := chunkSize / 10 // 10%

// 3. 组合加载和分割
loader := documentloaders.NewPDF("doc.pdf")
splitter := textsplitter.NewRecursiveCharacter(
    textsplitter.WithChunkSize(chunkSize),
    textsplitter.WithChunkOverlap(overlap),
)

docs, _ := loader.LoadAndSplit(ctx, splitter)
```

## 第三部分：Prompts 提示词模块

### 3.1 概述

Prompts 模块提供提示词模板管理，支持变量插值、条件逻辑和模板组合。

### 3.2 PromptTemplate

```go
import "github.com/tmc/langchaingo/prompts"

// 创建模板
template := `你是一个{role}。

用户问题：{question}

请用{style}的风格回答。`

prompt := prompts.NewPromptTemplate(
    template,
    []string{"role", "question", "style"},
)

// 格式化
result, err := prompt.Format(map[string]any{
    "role":     "历史学家",
    "question": "秦始皇是谁？",
    "style":    "简洁",
})

fmt.Println(result)
// 输出：
// 你是一个历史学家。
// 用户问题：秦始皇是谁？
// 请用简洁的风格回答。
```

### 3.3 ChatPromptTemplate

```go
// 多轮对话模板
chatPrompt := prompts.NewChatPromptTemplate([]prompts.MessageFormatter{
    prompts.NewSystemMessagePromptTemplate(
        "你是一个{role}。",
        []string{"role"},
    ),
    prompts.NewHumanMessagePromptTemplate(
        "{question}",
        []string{"question"},
    ),
})

messages, err := chatPrompt.FormatMessages(map[string]any{
    "role":     "助手",
    "question": "你好",
})

// 转换为 llms.MessageContent
// messages[0]: System message
// messages[1]: Human message
```

### 3.4 FewShotPromptTemplate

```go
// Few-shot 学习模板
examples := []map[string]string{
    {"input": "happy", "output": "sad"},
    {"input": "tall", "output": "short"},
}

examplePrompt := prompts.NewPromptTemplate(
    "输入：{input}\n输出：{output}",
    []string{"input", "output"},
)

fewShotPrompt := prompts.NewFewShotPromptTemplate(
    examples,
    examplePrompt,
    "给出反义词：\n\n{examples}\n输入：{input}\n输出：",
    []string{"input"},
)

result, _ := fewShotPrompt.Format(map[string]any{
    "input": "good",
})

// 输出：
// 给出反义词：
//
// 输入：happy
// 输出：sad
//
// 输入：tall
// 输出：short
//
// 输入：good
// 输出：
```

### 3.5 Jinja2 模板支持

```go
// 使用 Jinja2 语法（更强大）
template := `
{% if user_name %}
你好，{{ user_name }}！
{% else %}
你好！
{% endif %}

{% for item in items %}
- {{ item }}
{% endfor %}
`

prompt := prompts.NewPromptTemplate(
    template,
    []string{"user_name", "items"},
    prompts.WithTemplateFormat(prompts.TemplateFormatGonja), // Jinja2引擎
)

result, _ := prompt.Format(map[string]any{
    "user_name": "Alice",
    "items":     []string{"苹果", "香蕉"},
})
```

## 第四部分：OutputParser 输出解析器

### 4.1 概述

OutputParser 将 LLM 的文本输出解析为结构化数据，便于程序使用。

### 4.2 OutputParser 接口

```go
type OutputParser[T any] interface {
    // 解析输出
    Parse(ctx context.Context, text string) (T, error)
    
    // 带提示词的解析（用于修正）
    ParseWithPrompt(ctx context.Context, text string, prompt PromptValue) (T, error)
    
    // 获取格式化指令（给LLM）
    GetFormatInstructions() string
    
    // 类型标识
    Type() string
}
```

### 4.3 解析器类型

```mermaid
graph LR
    subgraph "**Output Parsers**"
        SIMPLE["**SimpleParser**<br/>直接返回文本"]
        
        STRUCTURED["**StructuredParser**<br/>JSON对象解析"]
        
        LIST["**CommaSeparatedListParser**<br/>逗号分隔列表"]
        
        REGEX["**RegexParser**<br/>正则表达式提取"]
        
        COMBINING["**CombiningParser**<br/>组合多个解析器"]
    end
    
    LLM["**LLM输出**<br/>文本"]
    OUTPUT["**结构化数据**<br/>Go类型"]
    
    LLM --> SIMPLE --> OUTPUT
    LLM --> STRUCTURED --> OUTPUT
    LLM --> LIST --> OUTPUT
    LLM --> REGEX --> OUTPUT
```

### 4.4 StructuredOutputParser

```go
import "github.com/tmc/langchaingo/outputparser"

// 定义输出结构
type Person struct {
    Name string `json:"name" description:"人物姓名"`
    Age  int    `json:"age" description:"年龄"`
    Bio  string `json:"bio" description:"简介"`
}

// 创建解析器
parser := outputparser.NewStructured[Person]()

// 获取格式化指令
instructions := parser.GetFormatInstructions()
fmt.Println(instructions)
// 输出：
// 请以JSON格式返回，包含以下字段：
// - name (string): 人物姓名
// - age (number): 年龄
// - bio (string): 简介

// 在提示词中使用
template := `提取人物信息：{text}

{format_instructions}`

prompt := prompts.NewPromptTemplate(template, []string{"text", "format_instructions"})

promptText, _ := prompt.Format(map[string]any{
    "text":                "爱因斯坦，享年76岁，著名物理学家",
    "format_instructions": instructions,
})

// 调用LLM
response, _ := llms.GenerateFromSinglePrompt(ctx, llm, promptText)

// 解析输出
person, err := parser.Parse(ctx, response)
fmt.Printf("%+v\n", person)
// 输出：{Name:爱因斯坦 Age:76 Bio:著名物理学家}
```

### 4.5 CommaSeparatedListParser

```go
parser := outputparser.NewCommaSeparatedList()

// LLM 输出
llmOutput := "苹果, 香蕉, 橙子, 葡萄"

// 解析
list, err := parser.Parse(ctx, llmOutput)
fmt.Println(list) // []string{"苹果", "香蕉", "橙子", "葡萄"}

// 格式化指令
instructions := parser.GetFormatInstructions()
// "请以逗号分隔的列表返回，例如：item1, item2, item3"
```

### 4.6 RegexParser

```go
// 使用正则表达式提取信息
parser := outputparser.NewRegex(
    `姓名：(?P<name>\w+)，年龄：(?P<age>\d+)`,
    []string{"name", "age"},
)

llmOutput := "姓名：张三，年龄：25"

result, err := parser.Parse(ctx, llmOutput)
// result: map[string]string{"name": "张三", "age": "25"}
```

### 4.7 完整示例

```go
// 定义输出结构
type MovieReview struct {
    Title  string   `json:"title" description:"电影标题"`
    Rating float64  `json:"rating" description:"评分(1-10)"`
    Pros   []string `json:"pros" description:"优点列表"`
    Cons   []string `json:"cons" description:"缺点列表"`
}

// 创建解析器
parser := outputparser.NewStructured[MovieReview]()

// 构建提示词
template := `分析这部电影：{movie_text}

{format_instructions}`

prompt := prompts.NewPromptTemplate(template, []string{"movie_text", "format_instructions"})

// 创建链
chain := chains.NewLLMChain(llm, prompt)
chain.OutputParser = parser

// 执行
result, _ := chains.Call(ctx, chain, map[string]any{
    "movie_text":          "《盗梦空间》是一部精彩的科幻电影...",
    "format_instructions": parser.GetFormatInstructions(),
})

review := result["text"].(MovieReview)
fmt.Printf("标题：%s\n", review.Title)
fmt.Printf("评分：%.1f\n", review.Rating)
fmt.Printf("优点：%v\n", review.Pros)
```

## 第五部分：综合实战

### 案例：构建完整的文档处理管道

```go
func buildDocumentPipeline(filePath string) error {
    ctx := context.Background()
    
    // 1. 加载文档
    loader := documentloaders.NewPDF(filePath)
    rawDocs, _ := loader.Load(ctx)
    
    // 2. 分割文档
    splitter := textsplitter.NewRecursiveCharacter(
        textsplitter.WithChunkSize(1000),
        textsplitter.WithChunkOverlap(100),
    )
    chunks, _ := splitter.SplitDocuments(rawDocs)
    
    // 3. 向量化并存储
    embedder, _ := embeddings.NewEmbedder(llm)
    store, _ := chroma.New(
        chroma.WithEmbedder(embedder),
    )
    store.AddDocuments(ctx, chunks)
    
    // 4. 创建检索链
    retriever := vectorstores.ToRetriever(store, 3)
    
    // 5. 使用自定义提示词
    template := `基于以下文档回答问题：

文档：
{context}

问题：{question}

{format_instructions}

回答：`
    
    prompt := prompts.NewPromptTemplate(template, 
        []string{"context", "question", "format_instructions"})
    
    // 6. 使用结构化输出
    type Answer struct {
        Answer     string   `json:"answer" description:"答案"`
        Sources    []string `json:"sources" description:"来源页码"`
        Confidence float64  `json:"confidence" description:"置信度(0-1)"`
    }
    
    parser := outputparser.NewStructured[Answer]()
    
    // 7. 构建完整链
    chain := chains.NewLLMChain(llm, prompt)
    chain.OutputParser = parser
    
    // 8. 查询
    docs, _ := retriever.GetRelevantDocuments(ctx, "主要内容是什么？")
    
    context := ""
    for _, doc := range docs {
        context += doc.PageContent + "\n\n"
    }
    
    result, _ := chains.Call(ctx, chain, map[string]any{
        "context":             context,
        "question":            "主要内容是什么？",
        "format_instructions": parser.GetFormatInstructions(),
    })
    
    answer := result["text"].(Answer)
    fmt.Printf("答案：%s\n", answer.Answer)
    fmt.Printf("来源：%v\n", answer.Sources)
    fmt.Printf("置信度：%.2f\n", answer.Confidence)
    
    return nil
}
```

## 总结

数据处理模块提供了完整的数据流水线：

1. **DocumentLoaders**：统一的文档加载接口
   - 支持多种格式（PDF、HTML、CSV等）
   - 批量加载和懒加载

2. **TextSplitter**：智能文本分割
   - RecursiveCharacter（推荐）
   - Token精确控制
   - 代码结构感知

3. **Prompts**：提示词工程
   - 模板变量管理
   - 多轮对话支持
   - Jinja2高级语法

4. **OutputParser**：结构化输出
   - JSON解析
   - 列表和正则
   - 类型安全

这些模块是构建复杂 AI 应用的基础设施。

