# MySQL私有知识库构建方案

## 1. 概述

构建一个包含MySQL官方文档和源码的私有知识库，支持语义检索，为智能体提供专业知识支持。

## 2. 知识库架构

```mermaid
graph TB
    subgraph "**数据源**"
        DOC["**MySQL文档**<br/>官方手册<br/>HTML/MD格式"]
        CODE["**MySQL源码**<br/>GitHub仓库<br/>C++/头文件"]
        BLOG["**技术博客**<br/>最佳实践<br/>案例分析"]
    end
    
    subgraph "**处理流程**"
        LOAD["**加载器**<br/>多格式支持"]
        CLEAN["**清洗器**<br/>去噪/标准化"]
        SPLIT["**分割器**<br/>智能分块"]
        EMBED["**嵌入器**<br/>向量化"]
    end
    
    subgraph "**存储**"
        VECTOR["**向量数据库**<br/>ChromaDB"]
        META["**元数据库**<br/>SQLite"]
    end
    
    subgraph "**检索**"
        SEARCH["**语义搜索**"]
        RERANK["**重排序**"]
        FILTER["**过滤器**"]
    end
    
    DOC --> LOAD
    CODE --> LOAD
    BLOG --> LOAD
    LOAD --> CLEAN --> SPLIT --> EMBED --> VECTOR
    EMBED --> META
    
    VECTOR --> SEARCH --> RERANK --> FILTER
    
    style VECTOR fill:#e8f5e9,stroke:#2e7d32,stroke-width:3px
    style EMBED fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
```

## 3. 数据源详情

### 3.1 MySQL官方文档

| 来源 | 格式 | 内容 | 大小(约) |
|------|------|------|---------|
| **MySQL 8.0 Reference Manual** | HTML | 完整参考手册 | ~100MB |
| **MySQL Internals** | HTML | 内部实现文档 | ~20MB |
| **MySQL Server Source Comments** | TXT | 源码注释 | ~50MB |

### 3.2 MySQL源码

| 仓库 | 分支 | 重点目录 | 用途 |
|------|------|---------|------|
| **mysql/mysql-server** | 8.0 | `sql/` | SQL层实现 |
| | | `storage/innobase/` | InnoDB存储引擎 |
| | | `include/` | 头文件定义 |
| | | `router/` | MySQL Router |

### 3.3 分块策略

```mermaid
graph LR
    subgraph "**文档分块**"
        DOC_CHUNK["**按章节分块**<br/>保留标题层级<br/>Chunk: 1000-2000字"]
    end
    
    subgraph "**代码分块**"
        CODE_CHUNK["**按函数/类分块**<br/>保留完整定义<br/>Chunk: 500-1500字"]
    end
    
    subgraph "**元数据**"
        META_DOC["来源、章节、版本"]
        META_CODE["文件路径、函数名、类型"]
    end
    
    DOC_CHUNK --> META_DOC
    CODE_CHUNK --> META_CODE
```

## 4. 实现方案

### 4.1 目录结构

```
knowledge-builder/
├── cmd/
│   └── builder/
│       └── main.go           # 入口
├── internal/
│   ├── loader/
│   │   ├── html.go           # HTML加载器
│   │   ├── markdown.go       # Markdown加载器
│   │   ├── code.go           # 代码加载器
│   │   └── loader.go         # 接口定义
│   ├── splitter/
│   │   ├── recursive.go      # 递归分割器
│   │   ├── code.go           # 代码分割器
│   │   └── splitter.go       # 接口定义
│   ├── embedder/
│   │   ├── ollama.go         # Ollama嵌入
│   │   └── embedder.go       # 接口定义
│   └── store/
│       ├── chroma.go         # ChromaDB存储
│       └── store.go          # 接口定义
├── scripts/
│   ├── download_docs.sh      # 下载文档
│   ├── clone_source.sh       # 克隆源码
│   └── build_index.sh        # 构建索引
└── configs/
    └── config.yaml           # 配置文件
```

### 4.2 配置文件

```yaml
# configs/config.yaml
knowledge:
  # 数据源
  sources:
    mysql_docs:
      type: html
      path: ./data/mysql-docs
      url: https://dev.mysql.com/doc/refman/8.0/en/
      
    mysql_source:
      type: code
      path: ./data/mysql-server
      repo: https://github.com/mysql/mysql-server.git
      branch: "8.0"
      include:
        - "sql/*.cc"
        - "sql/*.h"
        - "storage/innobase/**/*.cc"
        - "storage/innobase/**/*.h"
      exclude:
        - "*_test.cc"
        - "*_unittest.cc"
  
  # 分割配置
  splitter:
    doc:
      chunk_size: 1500
      chunk_overlap: 200
      separators:
        - "\n\n"
        - "\n"
        - ". "
    code:
      chunk_size: 1000
      chunk_overlap: 100
      by_function: true
  
  # 嵌入配置
  embedder:
    provider: ollama
    model: nomic-embed-text
    base_url: http://localhost:11434
    batch_size: 32
  
  # 存储配置
  store:
    type: chroma
    path: ./data/chroma
    collection: mysql_knowledge
```

## 5. 核心代码实现

### 5.1 主程序入口

```go
// cmd/builder/main.go
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/spf13/viper"
	"go.uber.org/zap"

	"db-agent/internal/knowledge/embedder"
	"db-agent/internal/knowledge/loader"
	"db-agent/internal/knowledge/splitter"
	"db-agent/internal/knowledge/store"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	viper.SetConfigFile(*configPath)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}

	// 初始化日志
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	ctx := context.Background()

	// 初始化组件
	emb, err := embedder.NewOllamaEmbedder(
		viper.GetString("knowledge.embedder.base_url"),
		viper.GetString("knowledge.embedder.model"),
	)
	if err != nil {
		logger.Fatal("初始化嵌入器失败", zap.Error(err))
	}

	st, err := store.NewChromaStore(
		viper.GetString("knowledge.store.path"),
		viper.GetString("knowledge.store.collection"),
		emb,
	)
	if err != nil {
		logger.Fatal("初始化存储失败", zap.Error(err))
	}

	// 处理每个数据源
	sources := viper.GetStringMap("knowledge.sources")
	for name, cfg := range sources {
		logger.Info("处理数据源", zap.String("name", name))
		
		cfgMap := cfg.(map[string]interface{})
		sourceType := cfgMap["type"].(string)
		sourcePath := cfgMap["path"].(string)

		// 选择加载器
		var ld loader.Loader
		switch sourceType {
		case "html":
			ld = loader.NewHTMLLoader(sourcePath)
		case "code":
			ld = loader.NewCodeLoader(sourcePath, cfgMap)
		default:
			logger.Warn("未知的数据源类型", zap.String("type", sourceType))
			continue
		}

		// 加载文档
		docs, err := ld.Load(ctx)
		if err != nil {
			logger.Error("加载文档失败", zap.Error(err))
			continue
		}
		logger.Info("加载完成", zap.Int("count", len(docs)))

		// 选择分割器
		var sp splitter.Splitter
		switch sourceType {
		case "html":
			sp = splitter.NewRecursiveSplitter(
				viper.GetInt("knowledge.splitter.doc.chunk_size"),
				viper.GetInt("knowledge.splitter.doc.chunk_overlap"),
			)
		case "code":
			sp = splitter.NewCodeSplitter(
				viper.GetInt("knowledge.splitter.code.chunk_size"),
				viper.GetInt("knowledge.splitter.code.chunk_overlap"),
			)
		}

		// 分割文档
		chunks, err := sp.Split(docs)
		if err != nil {
			logger.Error("分割文档失败", zap.Error(err))
			continue
		}
		logger.Info("分割完成", zap.Int("chunks", len(chunks)))

		// 存储到向量数据库
		if err := st.Add(ctx, chunks); err != nil {
			logger.Error("存储失败", zap.Error(err))
			continue
		}
		logger.Info("存储完成", zap.String("source", name))
	}

	logger.Info("知识库构建完成")
}
```

### 5.2 文档加载器

```go
// internal/knowledge/loader/loader.go
package loader

import (
	"context"

	"db-agent/internal/knowledge/types"
)

// Loader 文档加载器接口
type Loader interface {
	Load(ctx context.Context) ([]types.Document, error)
}

// types.Document 文档结构
// internal/knowledge/types/document.go
package types

type Document struct {
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata"`
}
```

```go
// internal/knowledge/loader/html.go
package loader

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"db-agent/internal/knowledge/types"
)

type HTMLLoader struct {
	basePath string
}

func NewHTMLLoader(basePath string) *HTMLLoader {
	return &HTMLLoader{basePath: basePath}
}

func (l *HTMLLoader) Load(ctx context.Context) ([]types.Document, error) {
	var docs []types.Document

	err := filepath.WalkDir(l.basePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		doc, err := goquery.NewDocumentFromReader(file)
		if err != nil {
			return err
		}

		// 提取标题
		title := doc.Find("title").Text()

		// 提取正文
		content := doc.Find("body").Text()
		content = cleanText(content)

		if len(content) > 100 { // 过滤过短的页面
			relPath, _ := filepath.Rel(l.basePath, path)
			docs = append(docs, types.Document{
				Content: content,
				Metadata: map[string]string{
					"source": relPath,
					"title":  title,
					"type":   "documentation",
				},
			})
		}

		return nil
	})

	return docs, err
}

func cleanText(text string) string {
	// 去除多余空白
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n")
}
```

```go
// internal/knowledge/loader/code.go
package loader

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"db-agent/internal/knowledge/types"
)

type CodeLoader struct {
	basePath string
	includes []string
	excludes []string
}

func NewCodeLoader(basePath string, cfg map[string]interface{}) *CodeLoader {
	loader := &CodeLoader{basePath: basePath}

	if inc, ok := cfg["include"].([]interface{}); ok {
		for _, p := range inc {
			loader.includes = append(loader.includes, p.(string))
		}
	}

	if exc, ok := cfg["exclude"].([]interface{}); ok {
		for _, p := range exc {
			loader.excludes = append(loader.excludes, p.(string))
		}
	}

	return loader
}

func (l *CodeLoader) Load(ctx context.Context) ([]types.Document, error) {
	var docs []types.Document

	err := filepath.WalkDir(l.basePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		relPath, _ := filepath.Rel(l.basePath, path)

		// 检查是否匹配include模式
		matched := false
		for _, pattern := range l.includes {
			if m, _ := filepath.Match(pattern, relPath); m {
				matched = true
				break
			}
			// 支持 ** 通配
			if strings.Contains(pattern, "**") {
				re := globToRegex(pattern)
				if re.MatchString(relPath) {
					matched = true
					break
				}
			}
		}

		if !matched {
			return nil
		}

		// 检查是否匹配exclude模式
		for _, pattern := range l.excludes {
			if m, _ := filepath.Match(pattern, filepath.Base(path)); m {
				return nil
			}
		}

		// 读取文件内容
		content, err := os.ReadFile(path)
		if err != nil {
			return nil // 跳过无法读取的文件
		}

		// 提取文件头注释作为描述
		description := extractHeaderComment(string(content))

		docs = append(docs, types.Document{
			Content: string(content),
			Metadata: map[string]string{
				"source":      relPath,
				"type":        "source_code",
				"language":    detectLanguage(path),
				"description": description,
			},
		})

		return nil
	})

	return docs, err
}

func detectLanguage(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".cc", ".cpp", ".cxx":
		return "cpp"
	case ".h", ".hpp":
		return "cpp_header"
	case ".c":
		return "c"
	case ".go":
		return "go"
	case ".py":
		return "python"
	default:
		return "unknown"
	}
}

func extractHeaderComment(content string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var comments []string
	inComment := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 单行注释
		if strings.HasPrefix(line, "//") {
			comments = append(comments, strings.TrimPrefix(line, "//"))
			continue
		}

		// 多行注释开始
		if strings.HasPrefix(line, "/*") {
			inComment = true
			line = strings.TrimPrefix(line, "/*")
		}

		// 多行注释中
		if inComment {
			if strings.Contains(line, "*/") {
				line = strings.Split(line, "*/")[0]
				comments = append(comments, line)
				break
			}
			comments = append(comments, strings.TrimPrefix(line, "*"))
			continue
		}

		// 非注释行，停止
		if line != "" && !strings.HasPrefix(line, "#") {
			break
		}
	}

	if len(comments) > 10 {
		comments = comments[:10]
	}
	return strings.Join(comments, " ")
}

func globToRegex(pattern string) *regexp.Regexp {
	pattern = strings.ReplaceAll(pattern, ".", "\\.")
	pattern = strings.ReplaceAll(pattern, "**/", ".*")
	pattern = strings.ReplaceAll(pattern, "*", "[^/]*")
	return regexp.MustCompile("^" + pattern + "$")
}
```

### 5.3 文本分割器

```go
// internal/knowledge/splitter/splitter.go
package splitter

import "db-agent/internal/knowledge/types"

type Splitter interface {
	Split(docs []types.Document) ([]types.Document, error)
}
```

```go
// internal/knowledge/splitter/recursive.go
package splitter

import (
	"strings"

	"db-agent/internal/knowledge/types"
)

type RecursiveSplitter struct {
	chunkSize    int
	chunkOverlap int
	separators   []string
}

func NewRecursiveSplitter(chunkSize, chunkOverlap int) *RecursiveSplitter {
	return &RecursiveSplitter{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
		separators:   []string{"\n\n", "\n", ". ", " "},
	}
}

func (s *RecursiveSplitter) Split(docs []types.Document) ([]types.Document, error) {
	var result []types.Document

	for _, doc := range docs {
		chunks := s.splitText(doc.Content, s.separators)

		for i, chunk := range chunks {
			if len(strings.TrimSpace(chunk)) < 50 {
				continue // 跳过过短的块
			}

			newDoc := types.Document{
				Content:  chunk,
				Metadata: copyMetadata(doc.Metadata),
			}
			newDoc.Metadata["chunk_index"] = string(rune(i))
			result = append(result, newDoc)
		}
	}

	return result, nil
}

func (s *RecursiveSplitter) splitText(text string, separators []string) []string {
	if len(text) <= s.chunkSize {
		return []string{text}
	}

	if len(separators) == 0 {
		return s.splitBySize(text)
	}

	sep := separators[0]
	parts := strings.Split(text, sep)
	
	var chunks []string
	var current strings.Builder

	for _, part := range parts {
		if current.Len()+len(part)+len(sep) > s.chunkSize && current.Len() > 0 {
			chunks = append(chunks, current.String())
			
			// 添加重叠部分
			overlap := getOverlap(current.String(), s.chunkOverlap)
			current.Reset()
			current.WriteString(overlap)
		}
		
		if current.Len() > 0 {
			current.WriteString(sep)
		}
		current.WriteString(part)
	}

	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}

	// 递归处理超长的块
	var result []string
	for _, chunk := range chunks {
		if len(chunk) > s.chunkSize {
			subChunks := s.splitText(chunk, separators[1:])
			result = append(result, subChunks...)
		} else {
			result = append(result, chunk)
		}
	}

	return result
}

func (s *RecursiveSplitter) splitBySize(text string) []string {
	var chunks []string
	for i := 0; i < len(text); i += s.chunkSize - s.chunkOverlap {
		end := i + s.chunkSize
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, text[i:end])
	}
	return chunks
}

func getOverlap(text string, size int) string {
	if len(text) <= size {
		return text
	}
	return text[len(text)-size:]
}

func copyMetadata(m map[string]string) map[string]string {
	result := make(map[string]string)
	for k, v := range m {
		result[k] = v
	}
	return result
}
```

```go
// internal/knowledge/splitter/code.go
package splitter

import (
	"regexp"
	"strings"

	"db-agent/internal/knowledge/types"
)

type CodeSplitter struct {
	chunkSize    int
	chunkOverlap int
}

func NewCodeSplitter(chunkSize, chunkOverlap int) *CodeSplitter {
	return &CodeSplitter{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
	}
}

func (s *CodeSplitter) Split(docs []types.Document) ([]types.Document, error) {
	var result []types.Document

	for _, doc := range docs {
		lang := doc.Metadata["language"]

		var chunks []codeChunk
		switch lang {
		case "cpp", "cpp_header", "c":
			chunks = s.splitCpp(doc.Content)
		default:
			// 默认使用普通分割
			chunks = s.splitGeneric(doc.Content)
		}

		for _, chunk := range chunks {
			newDoc := types.Document{
				Content:  chunk.content,
				Metadata: copyMetadata(doc.Metadata),
			}
			if chunk.name != "" {
				newDoc.Metadata["function"] = chunk.name
			}
			if chunk.chunkType != "" {
				newDoc.Metadata["chunk_type"] = chunk.chunkType
			}
			result = append(result, newDoc)
		}
	}

	return result, nil
}

type codeChunk struct {
	content   string
	name      string
	chunkType string
}

func (s *CodeSplitter) splitCpp(content string) []codeChunk {
	var chunks []codeChunk

	// 匹配函数定义
	funcPattern := regexp.MustCompile(`(?m)^[\w\s*&]+\s+(\w+)\s*\([^)]*\)\s*\{`)
	matches := funcPattern.FindAllStringSubmatchIndex(content, -1)

	if len(matches) == 0 {
		return s.splitGeneric(content)
	}

	lastEnd := 0
	for i, match := range matches {
		// 添加函数前的内容
		if match[0] > lastEnd {
			preContent := strings.TrimSpace(content[lastEnd:match[0]])
			if len(preContent) > 50 {
				chunks = append(chunks, codeChunk{
					content:   preContent,
					chunkType: "header",
				})
			}
		}

		// 找到函数结束位置
		funcEnd := findMatchingBrace(content, match[0])
		if funcEnd == -1 {
			funcEnd = len(content)
		}

		funcName := content[match[2]:match[3]]
		funcContent := content[match[0]:funcEnd]

		// 如果函数太大，进一步分割
		if len(funcContent) > s.chunkSize {
			subChunks := s.splitLargeFunction(funcContent, funcName)
			chunks = append(chunks, subChunks...)
		} else {
			chunks = append(chunks, codeChunk{
				content:   funcContent,
				name:      funcName,
				chunkType: "function",
			})
		}

		lastEnd = funcEnd
		
		// 限制数量
		if i > 500 {
			break
		}
	}

	// 添加剩余内容
	if lastEnd < len(content) {
		remaining := strings.TrimSpace(content[lastEnd:])
		if len(remaining) > 50 {
			chunks = append(chunks, codeChunk{
				content:   remaining,
				chunkType: "footer",
			})
		}
	}

	return chunks
}

func findMatchingBrace(content string, start int) int {
	depth := 0
	inString := false
	for i := start; i < len(content); i++ {
		c := content[i]
		
		if c == '"' && (i == 0 || content[i-1] != '\\') {
			inString = !inString
			continue
		}
		
		if inString {
			continue
		}
		
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

func (s *CodeSplitter) splitLargeFunction(content, funcName string) []codeChunk {
	var chunks []codeChunk
	lines := strings.Split(content, "\n")
	
	var current strings.Builder
	partIndex := 0
	
	for _, line := range lines {
		if current.Len()+len(line)+1 > s.chunkSize && current.Len() > 0 {
			chunks = append(chunks, codeChunk{
				content:   current.String(),
				name:      funcName,
				chunkType: "function_part",
			})
			partIndex++
			current.Reset()
		}
		current.WriteString(line)
		current.WriteString("\n")
	}
	
	if current.Len() > 0 {
		chunks = append(chunks, codeChunk{
			content:   current.String(),
			name:      funcName,
			chunkType: "function_part",
		})
	}
	
	return chunks
}

func (s *CodeSplitter) splitGeneric(content string) []codeChunk {
	lines := strings.Split(content, "\n")
	var chunks []codeChunk
	var current strings.Builder

	for _, line := range lines {
		if current.Len()+len(line)+1 > s.chunkSize && current.Len() > 0 {
			chunks = append(chunks, codeChunk{
				content:   current.String(),
				chunkType: "generic",
			})
			current.Reset()
		}
		current.WriteString(line)
		current.WriteString("\n")
	}

	if current.Len() > 0 {
		chunks = append(chunks, codeChunk{
			content:   current.String(),
			chunkType: "generic",
		})
	}

	return chunks
}
```

### 5.4 嵌入器

```go
// internal/knowledge/embedder/embedder.go
package embedder

import "context"

type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
}
```

```go
// internal/knowledge/embedder/ollama.go
package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type OllamaEmbedder struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewOllamaEmbedder(baseURL, model string) (*OllamaEmbedder, error) {
	return &OllamaEmbedder{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{},
	}, nil
}

type embedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type embedResponse struct {
	Embedding []float32 `json:"embedding"`
}

func (e *OllamaEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var results [][]float32
	
	for _, text := range texts {
		embedding, err := e.EmbedQuery(ctx, text)
		if err != nil {
			return nil, err
		}
		results = append(results, embedding)
	}
	
	return results, nil
}

func (e *OllamaEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	reqBody := embedRequest{
		Model:  e.model,
		Prompt: text,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/api/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama API error: %d", resp.StatusCode)
	}

	var result embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Embedding, nil
}
```

### 5.5 向量存储

```go
// internal/knowledge/store/store.go
package store

import (
	"context"

	"db-agent/internal/knowledge/types"
)

type Store interface {
	Add(ctx context.Context, docs []types.Document) error
	Search(ctx context.Context, query string, k int) ([]types.Document, error)
}
```

```go
// internal/knowledge/store/chroma.go
package store

import (
	"context"
	"fmt"

	chromago "github.com/amikos-tech/chroma-go"
	"github.com/amikos-tech/chroma-go/types"
	"github.com/google/uuid"

	"db-agent/internal/knowledge/embedder"
	ktypes "db-agent/internal/knowledge/types"
)

type ChromaStore struct {
	client     *chromago.Client
	collection *chromago.Collection
	embedder   embedder.Embedder
}

func NewChromaStore(path, collectionName string, emb embedder.Embedder) (*ChromaStore, error) {
	// 创建Chroma客户端
	client, err := chromago.NewClient(chromago.WithBasePath(path))
	if err != nil {
		return nil, fmt.Errorf("创建Chroma客户端失败: %w", err)
	}

	// 获取或创建集合
	collection, err := client.GetOrCreateCollection(
		context.Background(),
		collectionName,
		map[string]interface{}{},
		true,
		types.L2,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("创建集合失败: %w", err)
	}

	return &ChromaStore{
		client:     client,
		collection: collection,
		embedder:   emb,
	}, nil
}

func (s *ChromaStore) Add(ctx context.Context, docs []ktypes.Document) error {
	if len(docs) == 0 {
		return nil
	}

	batchSize := 100
	for i := 0; i < len(docs); i += batchSize {
		end := i + batchSize
		if end > len(docs) {
			end = len(docs)
		}
		batch := docs[i:end]

		// 提取内容
		var contents []string
		var ids []string
		var metadatas []map[string]interface{}

		for _, doc := range batch {
			contents = append(contents, doc.Content)
			ids = append(ids, uuid.New().String())
			
			metadata := make(map[string]interface{})
			for k, v := range doc.Metadata {
				metadata[k] = v
			}
			metadatas = append(metadatas, metadata)
		}

		// 生成嵌入向量
		embeddings, err := s.embedder.Embed(ctx, contents)
		if err != nil {
			return fmt.Errorf("生成嵌入失败: %w", err)
		}

		// 转换为Chroma格式
		chromaEmbeddings := make([]*types.Embedding, len(embeddings))
		for i, emb := range embeddings {
			float64Emb := make([]float64, len(emb))
			for j, v := range emb {
				float64Emb[j] = float64(v)
			}
			chromaEmbeddings[i] = types.NewEmbeddingFromFloat64(float64Emb)
		}

		// 添加到集合
		_, err = s.collection.Add(
			ctx,
			chromaEmbeddings,
			metadatas,
			contents,
			ids,
		)
		if err != nil {
			return fmt.Errorf("添加到Chroma失败: %w", err)
		}
	}

	return nil
}

func (s *ChromaStore) Search(ctx context.Context, query string, k int) ([]ktypes.Document, error) {
	// 生成查询向量
	queryEmb, err := s.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("生成查询向量失败: %w", err)
	}

	// 转换格式
	float64Emb := make([]float64, len(queryEmb))
	for i, v := range queryEmb {
		float64Emb[i] = float64(v)
	}
	chromaEmb := types.NewEmbeddingFromFloat64(float64Emb)

	// 查询
	results, err := s.collection.Query(
		ctx,
		[]*types.Embedding{chromaEmb},
		int32(k),
		nil,  // where
		nil,  // whereDocument
		[]string{"documents", "metadatas", "distances"},
	)
	if err != nil {
		return nil, fmt.Errorf("查询失败: %w", err)
	}

	// 转换结果
	var docs []ktypes.Document
	if len(results.Documents) > 0 && len(results.Documents[0]) > 0 {
		for i, content := range results.Documents[0] {
			doc := ktypes.Document{
				Content:  content,
				Metadata: make(map[string]string),
			}
			
			if len(results.Metadatas) > 0 && len(results.Metadatas[0]) > i {
				for k, v := range results.Metadatas[0][i] {
					doc.Metadata[k] = fmt.Sprintf("%v", v)
				}
			}
			
			if len(results.Distances) > 0 && len(results.Distances[0]) > i {
				doc.Metadata["distance"] = fmt.Sprintf("%.4f", results.Distances[0][i])
			}
			
			docs = append(docs, doc)
		}
	}

	return docs, nil
}
```

## 6. 构建脚本

### 6.1 下载MySQL文档

```bash
#!/bin/bash
# scripts/download_docs.sh

set -e

DATA_DIR="./data/mysql-docs"
BASE_URL="https://dev.mysql.com/doc/refman/8.0/en"

mkdir -p "$DATA_DIR"

echo "下载MySQL 8.0参考手册..."

# 使用wget递归下载
# 注意：这需要较长时间，建议使用官方提供的离线包
wget --recursive \
     --no-clobber \
     --page-requisites \
     --html-extension \
     --convert-links \
     --restrict-file-names=windows \
     --domains dev.mysql.com \
     --no-parent \
     --directory-prefix="$DATA_DIR" \
     "$BASE_URL/index.html" || true

echo "文档下载完成: $DATA_DIR"
```

### 6.2 克隆MySQL源码

```bash
#!/bin/bash
# scripts/clone_source.sh

set -e

DATA_DIR="./data/mysql-server"
REPO_URL="https://github.com/mysql/mysql-server.git"
BRANCH="8.0"

if [ -d "$DATA_DIR" ]; then
    echo "源码目录已存在，更新中..."
    cd "$DATA_DIR"
    git pull origin "$BRANCH"
else
    echo "克隆MySQL源码..."
    git clone --depth 1 --branch "$BRANCH" "$REPO_URL" "$DATA_DIR"
fi

echo "源码克隆完成: $DATA_DIR"
```

### 6.3 构建索引

```bash
#!/bin/bash
# scripts/build_index.sh

set -e

# 检查Ollama是否运行
if ! curl -s http://localhost:11434/api/tags > /dev/null; then
    echo "错误: Ollama未运行，请先启动Ollama"
    echo "运行: ollama serve"
    exit 1
fi

# 检查嵌入模型
if ! ollama list | grep -q "nomic-embed-text"; then
    echo "下载嵌入模型..."
    ollama pull nomic-embed-text
fi

# 运行知识库构建程序
echo "开始构建知识库索引..."
go run cmd/builder/main.go -config configs/config.yaml

echo "知识库构建完成！"
```

## 7. 使用说明

### 7.1 环境准备

```bash
# 1. 安装Ollama
curl -fsSL https://ollama.com/install.sh | sh

# 2. 启动Ollama
ollama serve

# 3. 下载嵌入模型
ollama pull nomic-embed-text

# 4. 下载LLM（可选，用于后续Agent）
ollama pull qwen2.5:7b-instruct
```

### 7.2 构建知识库

```bash
# 1. 下载文档
./scripts/download_docs.sh

# 2. 克隆源码
./scripts/clone_source.sh

# 3. 构建索引
./scripts/build_index.sh
```

### 7.3 查询测试

```go
// 简单测试代码
func main() {
    store, _ := store.NewChromaStore("./data/chroma", "mysql_knowledge", emb)
    
    results, _ := store.Search(context.Background(), "InnoDB锁机制", 5)
    
    for _, doc := range results {
        fmt.Printf("Source: %s\n", doc.Metadata["source"])
        fmt.Printf("Content: %s\n\n", doc.Content[:200])
    }
}
```

## 8. 总结

本方案实现了：

1. **多格式支持**：HTML文档、C++源码
2. **智能分割**：按语义（文档）和按函数（代码）分割
3. **本地嵌入**：使用Ollama + nomic-embed-text
4. **向量存储**：ChromaDB轻量级部署
5. **完整脚本**：一键下载和构建

知识库可用于后续的Agent检索增强。

---

*文档版本: v1.0*

