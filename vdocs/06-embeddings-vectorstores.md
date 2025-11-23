# LangChainGo Embeddings 与 VectorStores 模块详解

## 1. 模块概述

Embeddings（向量嵌入）和 VectorStores（向量存储）是构建 RAG（检索增强生成）系统的核心模块。Embeddings 将文本转换为高维向量，VectorStores 存储和检索这些向量，实现语义搜索。

### 核心价值

- **语义理解**：将文本转换为数值向量，捕捉语义信息
- **相似度搜索**：基于向量距离查找相关内容
- **知识库构建**：存储大量文档，快速检索
- **RAG 支持**：为 LLM 提供外部知识

## 2. Embeddings 嵌入模块

### 2.1 Embedder 接口

```go
type Embedder interface {
    // 嵌入单个文档
    EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error)
    
    // 嵌入查询（某些模型有不同的嵌入方式）
    EmbedQuery(ctx context.Context, text string) ([]float32, error)
}
```

### 2.2 支持的 Embedding 提供商

```mermaid
graph TB
    subgraph "**Embedding Providers**"
        BASE["**Embedder接口**<br/>统一抽象"]
        
        OPENAI["**OpenAI**<br/>text-embedding-3-small/large<br/>text-embedding-ada-002"]
        
        HUGGINGFACE["**HuggingFace**<br/>推理API<br/>多种开源模型"]
        
        GOOGLE["**Google Vertex AI**<br/>textembedding-gecko<br/>企业级"]
        
        BEDROCK["**AWS Bedrock**<br/>Titan Embeddings<br/>Cohere Embed"]
        
        JINA["**Jina AI**<br/>jina-embeddings-v2<br/>长文本支持"]
        
        VOYAGE["**Voyage AI**<br/>voyage-2<br/>高性能"]
        
        COHERE["**Cohere**<br/>embed-multilingual<br/>多语言"]
        
        CYBERTRON["**Cybertron**<br/>本地嵌入<br/>离线使用"]
    end
    
    BASE --> OPENAI
    BASE --> HUGGINGFACE
    BASE --> GOOGLE
    BASE --> BEDROCK
    BASE --> JINA
    BASE --> VOYAGE
    BASE --> COHERE
    BASE --> CYBERTRON
    
    style BASE fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style OPENAI fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style CYBERTRON fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
```

### 2.3 Embedding 使用示例

#### OpenAI Embeddings

```go
import "github.com/tmc/langchaingo/embeddings"

// 创建 OpenAI embedder
embedder, err := embeddings.NewEmbedder(llm)

// 嵌入文档（批量）
texts := []string{
    "Go is a programming language",
    "Python is widely used for AI",
    "Rust is memory safe",
}

vectors, err := embedder.EmbedDocuments(ctx, texts)
// vectors: [][]float32, 每个文档一个向量

// 嵌入查询
queryVector, err := embedder.EmbedQuery(ctx, "programming languages")
```

#### HuggingFace Embeddings

```go
import "github.com/tmc/langchaingo/embeddings/huggingface"

embedder, err := huggingface.NewHuggingface(
    huggingface.WithModel("sentence-transformers/all-MiniLM-L6-v2"),
    huggingface.WithToken(os.Getenv("HUGGINGFACE_API_TOKEN")),
)

vectors, err := embedder.EmbedDocuments(ctx, texts)
```

#### 本地 Embeddings (Cybertron)

```go
import "github.com/tmc/langchaingo/embeddings/cybertron"

// 无需 API，本地运行
embedder, err := cybertron.New(
    cybertron.WithModel("sentence-transformers/all-MiniLM-L6-v2"),
)

vectors, err := embedder.EmbedDocuments(ctx, texts)
```

### 2.4 Embedding 模型对比

| 提供商 | 模型 | 维度 | 特点 | 成本 |
|--------|------|------|------|------|
| **OpenAI** | text-embedding-3-small | 1536 | 快速、便宜 | $0.02/1M tokens |
| **OpenAI** | text-embedding-3-large | 3072 | 高质量 | $0.13/1M tokens |
| **OpenAI** | ada-002 | 1536 | 经典模型 | $0.10/1M tokens |
| **HuggingFace** | all-MiniLM-L6-v2 | 384 | 轻量、快速 | API费用 |
| **Jina AI** | jina-embeddings-v2 | 768 | 长文本(8K) | 按需 |
| **Cohere** | embed-multilingual-v3 | 1024 | 多语言 | 按需 |
| **Cybertron** | all-MiniLM-L6-v2 | 384 | 本地、免费 | 免费 |

## 3. VectorStores 向量存储模块

### 3.1 VectorStore 接口

```go
type VectorStore interface {
    // 添加文档（自动嵌入）
    AddDocuments(ctx context.Context, docs []schema.Document, options ...vectorstores.Option) ([]string, error)
    
    // 相似度搜索
    SimilaritySearch(ctx context.Context, query string, numDocuments int, options ...vectorstores.Option) ([]schema.Document, error)
}

// Retriever 适配器
type Retriever interface {
    GetRelevantDocuments(ctx context.Context, query string) ([]schema.Document, error)
}
```

### 3.2 支持的向量数据库

```mermaid
graph TB
    subgraph "**Vector Databases**"
        BASE["**VectorStore接口**<br/>统一抽象"]
        
        CHROMA["**Chroma**<br/>轻量级<br/>开发友好"]
        
        PINECONE["**Pinecone**<br/>云原生<br/>全托管"]
        
        WEAVIATE["**Weaviate**<br/>GraphQL<br/>混合搜索"]
        
        QDRANT["**Qdrant**<br/>高性能<br/>Rust编写"]
        
        PGVECTOR["**PostgreSQL**<br/>pgvector扩展<br/>关系+向量"]
        
        REDIS["**Redis**<br/>RediSearch<br/>内存存储"]
        
        MILVUS["**Milvus**<br/>大规模<br/>分布式"]
        
        MONGO["**MongoDB**<br/>Atlas Vector Search<br/>文档+向量"]
        
        OPENSEARCH["**OpenSearch**<br/>搜索引擎<br/>向量支持"]
        
        AZURE["**Azure AI Search**<br/>企业级<br/>Azure集成"]
    end
    
    BASE --> CHROMA
    BASE --> PINECONE
    BASE --> WEAVIATE
    BASE --> QDRANT
    BASE --> PGVECTOR
    BASE --> REDIS
    BASE --> MILVUS
    BASE --> MONGO
    BASE --> OPENSEARCH
    BASE --> AZURE
    
    style BASE fill:#ffcdd2,stroke:#b71c1c,stroke-width:4px
    style CHROMA fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style PINECONE fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style PGVECTOR fill:#fff3e0,stroke:#e65100,stroke-width:2px
```

### 3.3 VectorStore 使用示例

#### Chroma (开发推荐)

```go
import (
    "github.com/tmc/langchaingo/vectorstores/chroma"
    "github.com/tmc/langchaingo/embeddings"
)

// 创建 embedder
embedder, _ := embeddings.NewEmbedder(llm)

// 创建 Chroma 存储
store, err := chroma.New(
    chroma.WithChromaURL("http://localhost:8000"),
    chroma.WithEmbedder(embedder),
    chroma.WithNameSpace("my-collection"),
)

// 添加文档
docs := []schema.Document{
    {PageContent: "Go is a statically typed language"},
    {PageContent: "Python is dynamically typed"},
    {PageContent: "Rust ensures memory safety"},
}

ids, err := store.AddDocuments(ctx, docs)

// 相似度搜索
results, err := store.SimilaritySearch(ctx, "type safety", 2)
for _, doc := range results {
    fmt.Printf("Score: %.2f, Content: %s\n", doc.Score, doc.PageContent)
}
```

#### Pinecone (生产推荐)

```go
import "github.com/tmc/langchaingo/vectorstores/pinecone"

store, err := pinecone.New(
    ctx,
    pinecone.WithAPIKey(os.Getenv("PINECONE_API_KEY")),
    pinecone.WithEnvironment("us-west1-gcp"),
    pinecone.WithIndexName("langchain-index"),
    pinecone.WithEmbedder(embedder),
)

// 使用方式与 Chroma 相同
store.AddDocuments(ctx, docs)
results, _ := store.SimilaritySearch(ctx, query, 5)
```

#### PostgreSQL with pgvector

```go
import (
    "github.com/tmc/langchaingo/vectorstores/pgvector"
    "github.com/jackc/pgx/v5/pgxpool"
)

// 连接 PostgreSQL
pool, _ := pgxpool.New(ctx, connString)

// 创建 pgvector 存储
store, err := pgvector.New(
    ctx,
    pgvector.WithConn(pool),
    pgvector.WithEmbedder(embedder),
    pgvector.WithCollectionName("documents"),
)

// 需要先创建扩展和表
// CREATE EXTENSION vector;
// CREATE TABLE documents (id, embedding vector(1536), ...);

store.AddDocuments(ctx, docs)
```

#### Redis Vector Search

```go
import "github.com/tmc/langchaingo/vectorstores/redisvector"

store, err := redisvector.New(
    ctx,
    redisvector.WithConnectionURL("redis://localhost:6379"),
    redisvector.WithIndexName("doc-index"),
    redisvector.WithEmbedder(embedder),
)

store.AddDocuments(ctx, docs)
```

### 3.4 向量数据库对比

| 数据库 | 类型 | 部署 | 性能 | 适用场景 |
|--------|------|------|------|----------|
| **Chroma** | 专用向量DB | 本地/Docker | 中 | 开发、原型 |
| **Pinecone** | 云原生 | 托管SaaS | 高 | 生产、大规模 |
| **Weaviate** | 混合搜索 | 自托管/云 | 高 | 复杂搜索 |
| **Qdrant** | 高性能 | 自托管/云 | 高 | 高吞吐量 |
| **pgvector** | PostgreSQL扩展 | 自托管 | 中 | 已有PostgreSQL |
| **Redis** | 内存数据库 | 自托管/云 | 极高 | 低延迟 |
| **Milvus** | 分布式 | 自托管/云 | 极高 | 亿级规模 |
| **MongoDB** | 文档数据库 | 自托管/云 | 中 | 已有MongoDB |

## 4. RAG 系统完整流程

### 4.1 RAG 架构图

```mermaid
graph TB
    subgraph "**1. 索引阶段 (Indexing)**"
        DOCS["**原始文档**<br/>PDF, TXT, HTML..."]
        LOADER["**DocumentLoader**<br/>加载文档"]
        SPLITTER["**TextSplitter**<br/>分割文本"]
        EMBEDDER1["**Embedder**<br/>生成向量"]
        VECTORDB["**VectorStore**<br/>存储向量"]
    end
    
    subgraph "**2. 检索阶段 (Retrieval)**"
        QUERY["**用户查询**<br/>自然语言问题"]
        EMBEDDER2["**Embedder**<br/>查询向量化"]
        SEARCH["**相似度搜索**<br/>检索相关文档"]
    end
    
    subgraph "**3. 生成阶段 (Generation)**"
        PROMPT["**Prompt构建**<br/>问题+文档"]
        LLM["**LLM**<br/>生成答案"]
        ANSWER["**答案**<br/>基于知识库"]
    end
    
    DOCS --> LOADER
    LOADER --> SPLITTER
    SPLITTER --> EMBEDDER1
    EMBEDDER1 --> VECTORDB
    
    QUERY --> EMBEDDER2
    EMBEDDER2 --> SEARCH
    VECTORDB --> SEARCH
    
    SEARCH --> PROMPT
    QUERY --> PROMPT
    PROMPT --> LLM
    LLM --> ANSWER
    
    style DOCS fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style VECTORDB fill:#e8f5e9,stroke:#2e7d32,stroke-width:3px
    style LLM fill:#fff3e0,stroke:#e65100,stroke-width:3px
    style ANSWER fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
```

### 4.2 RAG 实现代码

```go
package main

import (
    "context"
    "fmt"
    
    "github.com/tmc/langchaingo/chains"
    "github.com/tmc/langchaingo/documentloaders"
    "github.com/tmc/langchaingo/embeddings"
    "github.com/tmc/langchaingo/llms/openai"
    "github.com/tmc/langchaingo/textsplitter"
    "github.com/tmc/langchaingo/vectorstores"
    "github.com/tmc/langchaingo/vectorstores/chroma"
)

func buildRAGSystem() error {
    ctx := context.Background()
    
    // 1. 创建 LLM
    llm, _ := openai.New()
    
    // 2. 创建 Embedder
    embedder, _ := embeddings.NewEmbedder(llm)
    
    // 3. 加载文档
    loader := documentloaders.NewText("knowledge_base.txt")
    docs, _ := loader.Load(ctx)
    
    // 4. 分割文档
    splitter := textsplitter.NewRecursiveCharacter(
        textsplitter.WithChunkSize(1000),
        textsplitter.WithChunkOverlap(200),
    )
    chunks, _ := splitter.SplitDocuments(docs)
    
    // 5. 创建向量存储并添加文档
    store, _ := chroma.New(
        chroma.WithChromaURL("http://localhost:8000"),
        chroma.WithEmbedder(embedder),
        chroma.WithNameSpace("knowledge"),
    )
    
    store.AddDocuments(ctx, chunks)
    
    // 6. 创建检索器
    retriever := vectorstores.ToRetriever(store, 5)
    
    // 7. 创建 RetrievalQA 链
    chain := chains.NewRetrievalQAFromLLM(llm, retriever)
    
    // 8. 查询
    result, _ := chains.Call(ctx, chain, map[string]any{
        "query": "什么是RAG？",
    })
    
    fmt.Println(result["answer"])
    return nil
}
```

## 5. 高级检索技术

### 5.1 混合搜索

```go
// 结合关键词搜索和向量搜索
type HybridRetriever struct {
    vectorStore   vectorstores.VectorStore
    keywordSearch *KeywordSearch
    alpha         float64 // 向量权重（0-1）
}

func (h *HybridRetriever) GetRelevantDocuments(ctx context.Context, query string) ([]schema.Document, error) {
    // 向量搜索
    vectorResults, _ := h.vectorStore.SimilaritySearch(ctx, query, 10)
    
    // 关键词搜索
    keywordResults, _ := h.keywordSearch.Search(query, 10)
    
    // 混合评分
    combined := h.combineResults(vectorResults, keywordResults)
    return combined[:5], nil
}
```

### 5.2 重排序 (Re-ranking)

```go
// 使用专门的重排序模型
func rerankResults(query string, docs []schema.Document) []schema.Document {
    // 使用 Cohere Rerank API 或本地模型
    scores := []float64{}
    
    for _, doc := range docs {
        score := rerankModel.Score(query, doc.PageContent)
        scores = append(scores, score)
    }
    
    // 按新分数排序
    return sortByScore(docs, scores)
}

// 使用
results, _ := store.SimilaritySearch(ctx, query, 20)
reranked := rerankResults(query, results)
topK := reranked[:5]
```

### 5.3 元数据过滤

```go
// 带元数据过滤的搜索
docs := []schema.Document{
    {
        PageContent: "Go programming guide",
        Metadata: map[string]any{
            "category": "programming",
            "language": "en",
            "date":     "2024-01-01",
        },
    },
}

store.AddDocuments(ctx, docs)

// 过滤搜索
results, _ := store.SimilaritySearch(ctx, "programming",  5,
    vectorstores.WithFilters(map[string]any{
        "category": "programming",
        "language": "en",
    }),
)
```

### 5.4 MMR (Maximal Marginal Relevance)

```go
// 最大边际相关性：在相关性和多样性间平衡
results, err := store.SimilaritySearch(ctx, query, 10,
    vectorstores.WithScoreThreshold(0.7),
    vectorstores.WithMMR(true),
    vectorstores.WithLambda(0.5), // 0=多样性, 1=相关性
)
```

## 6. 实战案例

### 案例1：文档问答系统

```go
func main() {
    // 初始化组件
    llm, _ := openai.New()
    embedder, _ := embeddings.NewEmbedder(llm)
    
    // 加载多个文档
    files := []string{"doc1.pdf", "doc2.txt", "doc3.md"}
    allDocs := []schema.Document{}
    
    for _, file := range files {
        loader := documentloaders.NewText(file)
        docs, _ := loader.Load(ctx)
        allDocs = append(allDocs, docs...)
    }
    
    // 分割
    splitter := textsplitter.NewRecursiveCharacter(
        textsplitter.WithChunkSize(500),
    )
    chunks, _ := splitter.SplitDocuments(allDocs)
    
    // 存储
    store, _ := chroma.New(
        chroma.WithEmbedder(embedder),
        chroma.WithNameSpace("docs"),
    )
    store.AddDocuments(ctx, chunks)
    
    // 查询
    retriever := vectorstores.ToRetriever(store, 3)
    chain := chains.NewRetrievalQAFromLLM(llm, retriever)
    chain.ReturnSourceDocuments = true
    
    result, _ := chains.Call(ctx, chain, map[string]any{
        "query": "总结所有文档的主要内容",
    })
    
    fmt.Println("答案:", result["answer"])
    
    // 显示来源
    sources := result["source_documents"].([]schema.Document)
    for i, doc := range sources {
        fmt.Printf("来源%d: %s\n", i+1, doc.Metadata["source"])
    }
}
```

### 案例2：多语言知识库

```go
// 使用多语言嵌入模型
embedder, _ := embeddings.NewEmbedder(llm)

// 存储不同语言的文档
docsEn := []schema.Document{
    {PageContent: "Go is efficient", Metadata: map[string]any{"lang": "en"}},
}
docsZh := []schema.Document{
    {PageContent: "Go语言高效", Metadata: map[string]any{"lang": "zh"}},
}

store.AddDocuments(ctx, docsEn)
store.AddDocuments(ctx, docsZh)

// 跨语言搜索
results, _ := store.SimilaritySearch(ctx, "efficiency", 5)
// 可以找到中文和英文的相关文档
```

### 案例3：实时更新知识库

```go
type LiveKnowledgeBase struct {
    store    vectorstores.VectorStore
    docIndex map[string][]string // 文档ID -> 向量IDs
    mu       sync.RWMutex
}

func (kb *LiveKnowledgeBase) UpdateDocument(ctx context.Context, docID string, newContent string) error {
    kb.mu.Lock()
    defer kb.mu.Unlock()
    
    // 1. 删除旧向量
    if oldIDs, exists := kb.docIndex[docID]; exists {
        for _, id := range oldIDs {
            kb.store.Delete(ctx, id)
        }
    }
    
    // 2. 分割新文档
    splitter := textsplitter.NewRecursiveCharacter()
    chunks, _ := splitter.SplitText(newContent)
    
    docs := make([]schema.Document, len(chunks))
    for i, chunk := range chunks {
        docs[i] = schema.Document{
            PageContent: chunk,
            Metadata:    map[string]any{"doc_id": docID},
        }
    }
    
    // 3. 添加新向量
    newIDs, _ := kb.store.AddDocuments(ctx, docs)
    kb.docIndex[docID] = newIDs
    
    return nil
}
```

## 7. 性能优化

### 7.1 批量嵌入

```go
// 批量处理，提高效率
batchSize := 100
for i := 0; i < len(docs); i += batchSize {
    end := i + batchSize
    if end > len(docs) {
        end = len(docs)
    }
    
    batch := docs[i:end]
    store.AddDocuments(ctx, batch)
}
```

### 7.2 缓存嵌入

```go
// 缓存文档嵌入，避免重复计算
type CachedEmbedder struct {
    embedder embeddings.Embedder
    cache    map[string][]float32
    mu       sync.RWMutex
}

func (ce *CachedEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
    ce.mu.RLock()
    if vec, exists := ce.cache[text]; exists {
        ce.mu.RUnlock()
        return vec, nil
    }
    ce.mu.RUnlock()
    
    vec, err := ce.embedder.EmbedQuery(ctx, text)
    if err == nil {
        ce.mu.Lock()
        ce.cache[text] = vec
        ce.mu.Unlock()
    }
    return vec, err
}
```

### 7.3 选择合适的向量维度

```go
// OpenAI 支持自定义维度（降低存储和计算成本）
embedder, _ := embeddings.NewEmbedder(llm,
    embeddings.WithDimensions(512), // 默认1536
)
```

## 8. 最佳实践

### 8.1 Chunk 大小选择

```go
// 不同场景的chunk大小建议
var chunkSizeMap = map[string]int{
    "问答系统":     500,  // 小chunk，精确匹配
    "文档摘要":     2000, // 大chunk，保留上下文
    "代码搜索":     200,  // 小chunk，函数级别
    "长文档分析":    1500, // 中等chunk
}

splitter := textsplitter.NewRecursiveCharacter(
    textsplitter.WithChunkSize(chunkSizeMap["问答系统"]),
    textsplitter.WithChunkOverlap(50), // 10%重叠
)
```

### 8.2 相似度阈值

```go
// 设置相似度阈值过滤低质量结果
results, _ := store.SimilaritySearch(ctx, query, 10,
    vectorstores.WithScoreThreshold(0.7), // 只返回分数>0.7的结果
)

if len(results) == 0 {
    return "抱歉，未找到相关信息"
}
```

### 8.3 元数据设计

```go
// 丰富的元数据便于过滤和溯源
doc := schema.Document{
    PageContent: content,
    Metadata: map[string]any{
        "source":     "report.pdf",
        "page":       5,
        "section":    "财务分析",
        "date":       "2024-01-15",
        "author":     "张三",
        "confidence": 0.95,
        "tags":       []string{"finance", "quarterly"},
    },
}
```

## 9. 总结

Embeddings 和 VectorStores 模块是 RAG 系统的基石，提供了：

1. **多样的 Embedding 选择**：OpenAI、HuggingFace、本地模型等
2. **丰富的向量数据库支持**：从轻量Chroma到大规模Milvus
3. **统一的接口**：轻松切换不同提供商
4. **高级检索技术**：混合搜索、重排序、MMR等
5. **易于集成**：与Chains无缝配合构建RAG

通过合理使用这些模块，可以：
- 构建强大的知识库问答系统
- 实现语义搜索引擎
- 为LLM提供外部知识支持
- 降低幻觉，提高答案准确性

RAG 是当前最实用的 LLM 应用模式之一。

