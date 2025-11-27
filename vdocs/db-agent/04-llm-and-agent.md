# 本地大模型与Agent设计

## 1. 本地大模型方案

### 1.1 小型主机配置建议

```mermaid
graph TB
    subgraph "**推荐配置**"
        subgraph "**最低配置 - 8GB RAM**"
            MIN_CPU["CPU: 4核"]
            MIN_RAM["内存: 8GB"]
            MIN_MODEL["模型: Qwen2.5-3B"]
            MIN_SPEED["速度: 5-10 tok/s"]
        end
        
        subgraph "**推荐配置 - 16GB RAM**"
            REC_CPU["CPU: 8核"]
            REC_RAM["内存: 16GB"]
            REC_MODEL["模型: Qwen2.5-7B"]
            REC_SPEED["速度: 10-20 tok/s"]
        end
        
        subgraph "**高性能 - GPU**"
            HIGH_GPU["GPU: RTX 3060+"]
            HIGH_VRAM["显存: 8GB+"]
            HIGH_MODEL["模型: Qwen2.5-7B"]
            HIGH_SPEED["速度: 50-100 tok/s"]
        end
    end
    
    style REC_CPU fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
    style REC_RAM fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

### 1.2 模型选择

| 模型 | 参数 | 内存需求 | 中文 | SQL能力 | 推荐场景 |
|------|------|---------|------|---------|---------|
| **Qwen2.5-7B-Instruct** | 7B | 8GB | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ | **首选** |
| **DeepSeek-Coder-V2-Lite** | 16B | 10GB | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | 代码场景 |
| **Qwen2.5-Coder-7B** | 7B | 8GB | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | SQL专精 |
| **Llama3.2-3B** | 3B | 4GB | ⭐⭐ | ⭐⭐⭐ | 资源受限 |
| **Qwen2.5-3B** | 3B | 4GB | ⭐⭐⭐⭐ | ⭐⭐⭐ | 资源受限+中文 |

### 1.3 Ollama部署

```bash
# 安装Ollama
curl -fsSL https://ollama.com/install.sh | sh

# 启动服务
ollama serve

# 下载推荐模型
ollama pull qwen2.5:7b-instruct     # 主模型
ollama pull nomic-embed-text        # 嵌入模型
ollama pull qwen2.5-coder:7b        # 代码模型（可选）

# 测试
ollama run qwen2.5:7b-instruct "解释MySQL的EXPLAIN输出"
```

### 1.4 Ollama配置优化

```bash
# 环境变量配置
export OLLAMA_NUM_PARALLEL=2        # 并行请求数
export OLLAMA_MAX_LOADED_MODELS=2   # 最大加载模型数
export OLLAMA_KEEP_ALIVE=5m         # 模型保持时间

# GPU配置
export OLLAMA_GPU_LAYERS=35         # GPU层数（根据显存调整）

# 内存配置（CPU推理）
export OLLAMA_NUM_GPU=0             # 禁用GPU
```

## 2. Agent架构设计

### 2.1 整体架构

```mermaid
graph TB
    subgraph "**DB Agent 架构**"
        INPUT["**用户输入**<br/>自然语言问题"]
        
        subgraph "**意图理解层**"
            CLASSIFY["**意图分类**<br/>问题类型识别"]
            EXTRACT["**实体提取**<br/>表名/列名等"]
        end
        
        subgraph "**知识增强层**"
            RAG["**RAG检索**<br/>知识库查询"]
            CONTEXT["**上下文构建**<br/>Prompt组装"]
        end
        
        subgraph "**规划执行层**"
            PLANNER["**任务规划器**<br/>ReAct模式"]
            EXECUTOR["**工具执行器**<br/>MCP调用"]
            MEMORY["**执行记忆**<br/>步骤记录"]
        end
        
        subgraph "**输出生成层**"
            SYNTHESIZE["**结果综合**<br/>多结果整合"]
            FORMAT["**格式化**<br/>结构化输出"]
        end
        
        OUTPUT["**最终答案**<br/>建议/SQL/分析"]
    end
    
    INPUT --> CLASSIFY --> EXTRACT
    EXTRACT --> RAG --> CONTEXT
    CONTEXT --> PLANNER
    PLANNER --> EXECUTOR --> MEMORY
    MEMORY -.反馈.-> PLANNER
    EXECUTOR --> SYNTHESIZE --> FORMAT --> OUTPUT
    
    style PLANNER fill:#ffcdd2,stroke:#b71c1c,stroke-width:3px
    style RAG fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
```

### 2.2 Agent工作流程

```mermaid
sequenceDiagram
    participant **User** as **用户**
    participant **Agent** as **Agent**
    participant **LLM** as **Qwen2.5**
    participant **RAG** as **知识库**
    participant **MCP** as **MCP Server**
    
    **User**->>**Agent**: "users表查询很慢，如何优化？"
    
    **Agent**->>**LLM**: 意图分类
    **LLM**-->>**Agent**: 类型: 查询优化
    
    **Agent**->>**RAG**: 检索"MySQL查询优化"
    **RAG**-->>**Agent**: 相关文档片段
    
    **Agent**->>**LLM**: 规划执行步骤<br/>(带知识上下文)
    **LLM**-->>**Agent**: 计划:<br/>1. 查看表结构<br/>2. 分析执行计划<br/>3. 检查索引
    
    loop ReAct循环
        **Agent**->>**MCP**: describe_table(users)
        **MCP**-->>**Agent**: 表结构
        
        **Agent**->>**MCP**: show_indexes(users)
        **MCP**-->>**Agent**: 索引信息
        
        **Agent**->>**LLM**: 分析当前状态<br/>决定下一步
        **LLM**-->>**Agent**: 需要EXPLAIN
        
        **Agent**->>**MCP**: explain_query(SELECT...)
        **MCP**-->>**Agent**: 执行计划
        
        **Agent**->>**LLM**: 所有信息已收集<br/>生成优化建议
        **LLM**-->>**Agent**: 最终答案
    end
    
    **Agent**-->>**User**: 优化建议:<br/>1. 添加索引...<br/>2. 改写SQL...
```

### 2.3 意图分类

```go
// internal/agent/intent/classifier.go
package intent

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

// 意图类型
type Intent string

const (
	IntentQueryOptimization Intent = "query_optimization"  // 查询优化
	IntentSlowQueryAnalysis Intent = "slow_query_analysis" // 慢查询分析
	IntentIndexAdvice       Intent = "index_advice"        // 索引建议
	IntentSchemaDesign      Intent = "schema_design"       // 表设计
	IntentPerformanceMonitor Intent = "performance_monitor" // 性能监控
	IntentErrorDiagnosis    Intent = "error_diagnosis"      // 错误诊断
	IntentDataQuery         Intent = "data_query"           // 数据查询
	IntentGeneral           Intent = "general"              // 通用问题
)

type IntentResult struct {
	Intent      Intent
	Confidence  float64
	Entities    map[string]string
	SubIntents  []Intent
}

type Classifier struct {
	llm llms.Model
}

func NewClassifier(llm llms.Model) *Classifier {
	return &Classifier{llm: llm}
}

const classifyPrompt = `你是一个MySQL数据库问题分类器。分析用户问题，输出JSON格式的分类结果。

可用分类：
- query_optimization: 查询优化、SQL改写
- slow_query_analysis: 慢查询分析、性能问题
- index_advice: 索引建议、索引优化
- schema_design: 表结构设计、字段设计
- performance_monitor: 性能监控、状态查看
- error_diagnosis: 错误诊断、故障排查
- data_query: 数据查询、信息获取
- general: 通用MySQL知识问题

用户问题：%s

输出JSON（仅输出JSON，无其他内容）：
{"intent": "分类", "confidence": 0.9, "entities": {"table": "表名", "column": "列名"}, "sub_intents": []}`

func (c *Classifier) Classify(ctx context.Context, question string) (*IntentResult, error) {
	prompt := fmt.Sprintf(classifyPrompt, question)

	response, err := llms.GenerateFromSinglePrompt(ctx, c.llm, prompt,
		llms.WithTemperature(0.1),
		llms.WithMaxTokens(200),
	)
	if err != nil {
		return nil, err
	}

	// 解析JSON
	result := &IntentResult{
		Entities: make(map[string]string),
	}
	
	// 简化解析（实际应使用JSON解析）
	if strings.Contains(response, "query_optimization") {
		result.Intent = IntentQueryOptimization
	} else if strings.Contains(response, "slow_query") {
		result.Intent = IntentSlowQueryAnalysis
	} else if strings.Contains(response, "index") {
		result.Intent = IntentIndexAdvice
	} else if strings.Contains(response, "schema") {
		result.Intent = IntentSchemaDesign
	} else if strings.Contains(response, "monitor") {
		result.Intent = IntentPerformanceMonitor
	} else if strings.Contains(response, "error") || strings.Contains(response, "diagnosis") {
		result.Intent = IntentErrorDiagnosis
	} else if strings.Contains(response, "data_query") {
		result.Intent = IntentDataQuery
	} else {
		result.Intent = IntentGeneral
	}

	result.Confidence = 0.8
	return result, nil
}
```

### 2.4 ReAct Agent实现

```go
// internal/agent/react/agent.go
package react

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/tmc/langchaingo/llms"
	
	"db-agent/internal/agent/intent"
	"db-agent/internal/knowledge/store"
	"db-agent/internal/mcp/client"
)

// Agent ReAct模式Agent
type Agent struct {
	llm        llms.Model
	mcpClient  *client.MCPClient
	knowledge  store.Store
	classifier *intent.Classifier
	maxSteps   int
}

type AgentConfig struct {
	LLM       llms.Model
	MCPClient *client.MCPClient
	Knowledge store.Store
	MaxSteps  int
}

func NewAgent(cfg *AgentConfig) *Agent {
	return &Agent{
		llm:        cfg.LLM,
		mcpClient:  cfg.MCPClient,
		knowledge:  cfg.Knowledge,
		classifier: intent.NewClassifier(cfg.LLM),
		maxSteps:   cfg.MaxSteps,
	}
}

// 执行步骤
type Step struct {
	Thought     string
	Action      string
	ActionInput string
	Observation string
}

// 执行结果
type Result struct {
	Answer     string
	Steps      []Step
	ToolsCalled []string
	Confidence float64
}

func (a *Agent) Run(ctx context.Context, question string) (*Result, error) {
	// 1. 意图分类
	intentResult, err := a.classifier.Classify(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("意图分类失败: %w", err)
	}

	// 2. 检索知识库
	var knowledgeContext string
	if a.knowledge != nil {
		docs, err := a.knowledge.Search(ctx, question, 3)
		if err == nil && len(docs) > 0 {
			var contexts []string
			for _, doc := range docs {
				contexts = append(contexts, doc.Content)
			}
			knowledgeContext = strings.Join(contexts, "\n\n")
		}
	}

	// 3. 获取可用工具
	tools, err := a.mcpClient.ListTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取工具列表失败: %w", err)
	}

	// 4. 构建系统提示
	systemPrompt := a.buildSystemPrompt(intentResult, tools, knowledgeContext)

	// 5. ReAct循环
	var steps []Step
	var toolsCalled []string
	scratchpad := ""

	for i := 0; i < a.maxSteps; i++ {
		// 构建完整提示
		prompt := a.buildPrompt(systemPrompt, question, scratchpad)

		// 调用LLM
		response, err := llms.GenerateFromSinglePrompt(ctx, a.llm, prompt,
			llms.WithTemperature(0.3),
			llms.WithMaxTokens(1000),
			llms.WithStopWords([]string{"\nObservation:"}),
		)
		if err != nil {
			return nil, fmt.Errorf("LLM调用失败: %w", err)
		}

		// 解析响应
		step := a.parseResponse(response)
		steps = append(steps, step)

		// 检查是否完成
		if step.Action == "Final Answer" {
			return &Result{
				Answer:      step.ActionInput,
				Steps:       steps,
				ToolsCalled: toolsCalled,
				Confidence:  0.85,
			}, nil
		}

		// 执行工具
		observation, err := a.executeTool(ctx, step.Action, step.ActionInput)
		if err != nil {
			observation = fmt.Sprintf("工具执行错误: %v", err)
		}
		
		step.Observation = observation
		toolsCalled = append(toolsCalled, step.Action)

		// 更新scratchpad
		scratchpad += fmt.Sprintf("\nThought: %s\nAction: %s\nAction Input: %s\nObservation: %s\n",
			step.Thought, step.Action, step.ActionInput, observation)
	}

	return &Result{
		Answer:      "达到最大步骤数，未能得出结论",
		Steps:       steps,
		ToolsCalled: toolsCalled,
		Confidence:  0.3,
	}, nil
}

func (a *Agent) buildSystemPrompt(intent *intent.IntentResult, tools []client.Tool, knowledge string) string {
	var toolDescs []string
	for _, tool := range tools {
		toolDescs = append(toolDescs, fmt.Sprintf("- %s: %s", tool.Name, tool.Description))
	}

	prompt := fmt.Sprintf(`你是一个专业的MySQL数据库助手，帮助用户解决数据库问题。

## 当前任务类型
%s

## 可用工具
%s

## 相关知识
%s

## 执行规则
1. 按照 Thought -> Action -> Action Input 的格式思考和行动
2. 每次只执行一个工具调用
3. 仔细分析工具返回的Observation
4. 得出结论时使用 "Action: Final Answer"
5. 给出具体、可操作的建议

## 输出格式
Thought: 你的思考过程
Action: 工具名称（或 Final Answer）
Action Input: 工具参数或最终答案`,
		intent.Intent,
		strings.Join(toolDescs, "\n"),
		knowledge,
	)

	return prompt
}

func (a *Agent) buildPrompt(systemPrompt, question, scratchpad string) string {
	return fmt.Sprintf(`%s

## 用户问题
%s

## 执行过程
%s

请继续思考和行动：
Thought:`, systemPrompt, question, scratchpad)
}

func (a *Agent) parseResponse(response string) Step {
	step := Step{}

	// 提取Thought
	thoughtMatch := regexp.MustCompile(`(?s)(.+?)(?:\nAction:|$)`).FindStringSubmatch(response)
	if len(thoughtMatch) > 1 {
		step.Thought = strings.TrimSpace(thoughtMatch[1])
	}

	// 提取Action
	actionMatch := regexp.MustCompile(`Action:\s*(.+)`).FindStringSubmatch(response)
	if len(actionMatch) > 1 {
		step.Action = strings.TrimSpace(actionMatch[1])
	}

	// 提取Action Input
	inputMatch := regexp.MustCompile(`Action Input:\s*(.+)`).FindStringSubmatch(response)
	if len(inputMatch) > 1 {
		step.ActionInput = strings.TrimSpace(inputMatch[1])
	}

	return step
}

func (a *Agent) executeTool(ctx context.Context, toolName, input string) (string, error) {
	// 解析输入参数
	args := make(map[string]interface{})
	
	// 简单参数解析
	if strings.HasPrefix(input, "{") {
		// JSON格式
		// json.Unmarshal...
	} else {
		// 根据工具类型处理
		switch toolName {
		case "execute_query", "explain_query":
			args["query"] = input
		case "describe_table", "show_indexes", "show_create_table":
			args["table"] = input
		case "show_variables", "show_status":
			args["pattern"] = input
		default:
			args["input"] = input
		}
	}

	result, err := a.mcpClient.CallTool(ctx, toolName, args)
	if err != nil {
		return "", err
	}

	// 提取文本内容
	if len(result.Content) > 0 {
		return result.Content[0].Text, nil
	}
	return "无返回内容", nil
}
```

### 2.5 提示工程

```go
// internal/agent/prompts/templates.go
package prompts

import (
	"fmt"
	"strings"
)

// 查询优化提示模板
const QueryOptimizationPrompt = `你是一个MySQL查询优化专家。

## 任务
分析以下SQL查询并提供优化建议。

## 分析步骤
1. 检查表结构和索引
2. 分析EXPLAIN执行计划
3. 识别性能瓶颈
4. 提出具体优化方案

## 用户查询
{{.Query}}

## 表信息
{{.TableInfo}}

## 执行计划
{{.ExplainResult}}

## 索引信息
{{.IndexInfo}}

请提供：
1. 问题诊断
2. 优化建议（按优先级排序）
3. 优化后的SQL（如适用）
4. 预期改进效果`

// 慢查询分析模板
const SlowQueryAnalysisPrompt = `你是一个MySQL性能分析专家。

## 任务
分析慢查询并找出原因。

## 慢查询信息
{{.SlowQueryLog}}

## 系统状态
{{.SystemStatus}}

## 表结构
{{.TableStructure}}

请分析：
1. 慢查询的根本原因
2. 涉及的表和索引问题
3. 系统层面的问题
4. 具体解决方案`

// 索引建议模板
const IndexAdvicePrompt = `你是一个MySQL索引优化专家。

## 任务
为以下场景提供索引优化建议。

## 查询模式
{{.QueryPatterns}}

## 现有索引
{{.ExistingIndexes}}

## 表结构
{{.TableStructure}}

## 数据特征
{{.DataCharacteristics}}

请提供：
1. 建议添加的索引
2. 建议删除的冗余索引
3. 索引设计理由
4. CREATE INDEX 语句`

// 错误诊断模板
const ErrorDiagnosisPrompt = `你是一个MySQL故障诊断专家。

## 任务
诊断以下错误并提供解决方案。

## 错误信息
{{.ErrorMessage}}

## 相关日志
{{.Logs}}

## 系统状态
{{.SystemStatus}}

## 知识库参考
{{.KnowledgeContext}}

请提供：
1. 错误原因分析
2. 解决步骤
3. 预防措施`

// 模板渲染器
type TemplateRenderer struct {
	templates map[string]string
}

func NewTemplateRenderer() *TemplateRenderer {
	return &TemplateRenderer{
		templates: map[string]string{
			"query_optimization": QueryOptimizationPrompt,
			"slow_query_analysis": SlowQueryAnalysisPrompt,
			"index_advice":        IndexAdvicePrompt,
			"error_diagnosis":     ErrorDiagnosisPrompt,
		},
	}
}

func (r *TemplateRenderer) Render(templateName string, data map[string]string) string {
	template, ok := r.templates[templateName]
	if !ok {
		return ""
	}

	result := template
	for key, value := range data {
		placeholder := fmt.Sprintf("{{.%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}

	// 清理未填充的占位符
	result = regexp.MustCompile(`\{\{\..*?\}\}`).ReplaceAllString(result, "无")

	return result
}
```

### 2.6 执行记忆

```go
// internal/agent/memory/memory.go
package memory

import (
	"context"
	"sync"
	"time"
)

// 会话记忆
type SessionMemory struct {
	messages []Message
	mu       sync.RWMutex
	maxSize  int
}

type Message struct {
	Role      string    // user, assistant, system, tool
	Content   string
	Timestamp time.Time
	ToolName  string // 工具调用时的工具名
	ToolArgs  string // 工具参数
}

func NewSessionMemory(maxSize int) *SessionMemory {
	return &SessionMemory{
		messages: make([]Message, 0),
		maxSize:  maxSize,
	}
}

func (m *SessionMemory) Add(role, content string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, Message{
		Role:      role,
		Content:   content,
		Timestamp: time.Now(),
	})

	// 保持窗口大小
	if len(m.messages) > m.maxSize {
		m.messages = m.messages[len(m.messages)-m.maxSize:]
	}
}

func (m *SessionMemory) AddToolCall(toolName, args, result string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, Message{
		Role:      "tool",
		Content:   result,
		ToolName:  toolName,
		ToolArgs:  args,
		Timestamp: time.Now(),
	})
}

func (m *SessionMemory) GetHistory() []Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]Message, len(m.messages))
	copy(result, m.messages)
	return result
}

func (m *SessionMemory) GetFormattedHistory() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var history strings.Builder
	for _, msg := range m.messages {
		switch msg.Role {
		case "user":
			history.WriteString(fmt.Sprintf("用户: %s\n", msg.Content))
		case "assistant":
			history.WriteString(fmt.Sprintf("助手: %s\n", msg.Content))
		case "tool":
			history.WriteString(fmt.Sprintf("[工具: %s]\n%s\n", msg.ToolName, msg.Content))
		}
	}
	return history.String()
}

func (m *SessionMemory) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = make([]Message, 0)
}

// 会话管理器
type SessionManager struct {
	sessions map[string]*SessionMemory
	mu       sync.RWMutex
	ttl      time.Duration
}

func NewSessionManager(ttl time.Duration) *SessionManager {
	sm := &SessionManager{
		sessions: make(map[string]*SessionMemory),
		ttl:      ttl,
	}
	
	// 启动清理协程
	go sm.cleanup()
	
	return sm
}

func (sm *SessionManager) GetSession(sessionID string) *SessionMemory {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if session, ok := sm.sessions[sessionID]; ok {
		return session
	}

	session := NewSessionMemory(20)
	sm.sessions[sessionID] = session
	return session
}

func (sm *SessionManager) cleanup() {
	ticker := time.NewTicker(time.Minute * 5)
	for range ticker.C {
		sm.mu.Lock()
		for id, session := range sm.sessions {
			history := session.GetHistory()
			if len(history) > 0 {
				lastMsg := history[len(history)-1]
				if time.Since(lastMsg.Timestamp) > sm.ttl {
					delete(sm.sessions, id)
				}
			}
		}
		sm.mu.Unlock()
	}
}
```

## 3. 完整Agent服务

### 3.1 服务入口

```go
// cmd/agent/main.go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tmc/langchaingo/llms/ollama"
	"go.uber.org/zap"

	"db-agent/internal/agent/memory"
	"db-agent/internal/agent/react"
	"db-agent/internal/knowledge/store"
	"db-agent/internal/mcp/client"
)

func main() {
	configPath := flag.String("config", "configs/agent.yaml", "配置文件路径")
	flag.Parse()

	// 初始化日志
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// 加载配置
	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	ctx := context.Background()

	// 初始化LLM
	llm, err := ollama.New(
		ollama.WithModel(cfg.LLM.Model),
		ollama.WithServerURL(cfg.LLM.BaseURL),
	)
	if err != nil {
		log.Fatalf("初始化LLM失败: %v", err)
	}

	// 初始化知识库
	var knowledgeStore store.Store
	if cfg.Knowledge.Enabled {
		knowledgeStore, err = store.NewChromaStore(
			cfg.Knowledge.ChromaPath,
			cfg.Knowledge.Collection,
			nil, // 使用内置embedder
		)
		if err != nil {
			logger.Warn("初始化知识库失败，将禁用RAG", zap.Error(err))
		}
	}

	// 初始化MCP客户端
	mcpClient, err := client.NewMCPClient(cfg.MCP.URL, cfg.MCP.Token)
	if err != nil {
		log.Fatalf("初始化MCP客户端失败: %v", err)
	}

	// 创建Agent
	agent := react.NewAgent(&react.AgentConfig{
		LLM:       llm,
		MCPClient: mcpClient,
		Knowledge: knowledgeStore,
		MaxSteps:  cfg.Agent.MaxSteps,
	})

	// 会话管理
	sessionManager := memory.NewSessionManager(time.Hour)

	// 启动HTTP服务
	router := gin.Default()
	
	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 聊天接口
	router.POST("/chat", func(c *gin.Context) {
		var req struct {
			SessionID string `json:"session_id"`
			Message   string `json:"message"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效请求"})
			return
		}

		// 获取会话
		session := sessionManager.GetSession(req.SessionID)
		session.Add("user", req.Message)

		// 执行Agent
		result, err := agent.Run(ctx, req.Message)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// 保存响应
		session.Add("assistant", result.Answer)

		c.JSON(http.StatusOK, gin.H{
			"answer":       result.Answer,
			"steps":        result.Steps,
			"tools_called": result.ToolsCalled,
			"confidence":   result.Confidence,
		})
	})

	// 启动服务
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		logger.Info("启动Agent服务", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("服务启动失败", zap.Error(err))
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务关闭失败", zap.Error(err))
	}
	
	logger.Info("服务已关闭")
}
```

### 3.2 配置文件

```yaml
# configs/agent.yaml
server:
  host: "0.0.0.0"
  port: 8081

llm:
  provider: "ollama"
  model: "qwen2.5:7b-instruct"
  base_url: "http://localhost:11434"
  temperature: 0.3
  max_tokens: 2000

mcp:
  url: "http://localhost:8080/mcp"
  token: "dev-token-xxx"

knowledge:
  enabled: true
  chroma_path: "./data/chroma"
  collection: "mysql_knowledge"

agent:
  max_steps: 10
  timeout: 60s
```

## 4. 使用示例

### 4.1 启动服务

```bash
# 1. 启动Ollama
ollama serve

# 2. 启动MCP Server
go run cmd/mcp-server/main.go -config configs/mcp-server.yaml &

# 3. 启动Agent
go run cmd/agent/main.go -config configs/agent.yaml
```

### 4.2 API调用

```bash
# 查询优化
curl -X POST http://localhost:8081/chat \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "user123",
    "message": "SELECT * FROM orders WHERE created_at > \"2024-01-01\" 这个查询很慢，怎么优化？"
  }'

# 响应示例
{
  "answer": "根据分析，建议以下优化方案：\n\n1. **添加索引**\n```sql\nCREATE INDEX idx_orders_created_at ON orders(created_at);\n```\n\n2. **避免SELECT ***\n只查询需要的列...",
  "steps": [
    {"thought": "需要先了解表结构", "action": "describe_table", ...},
    {"thought": "检查现有索引", "action": "show_indexes", ...},
    {"thought": "分析执行计划", "action": "explain_query", ...}
  ],
  "tools_called": ["describe_table", "show_indexes", "explain_query"],
  "confidence": 0.85
}
```

## 5. 总结

本设计实现了：

1. **本地LLM部署**：基于Ollama + Qwen2.5
2. **ReAct Agent**：思考-行动循环
3. **知识增强**：RAG检索MySQL知识
4. **意图理解**：问题分类和实体提取
5. **会话记忆**：多轮对话支持
6. **提示工程**：针对不同场景的模板

---

*文档版本: v1.0*

