// Package react provides ReAct agent implementation
package react

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/tmc/langchaingo/llms"

	"db-agent/internal/mcp/client"
)

// Agent ReAct模式Agent
type Agent struct {
	llm       llms.Model
	mcpClient *client.MCPClient
	maxSteps  int
}

// Config Agent配置
type Config struct {
	LLM       llms.Model
	MCPClient *client.MCPClient
	MaxSteps  int
}

// NewAgent 创建Agent
func NewAgent(cfg *Config) *Agent {
	maxSteps := cfg.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 10
	}
	return &Agent{
		llm:       cfg.LLM,
		mcpClient: cfg.MCPClient,
		maxSteps:  maxSteps,
	}
}

// Step 执行步骤
type Step struct {
	Thought     string `json:"thought"`
	Action      string `json:"action"`
	ActionInput string `json:"action_input"`
	Observation string `json:"observation"`
}

// Result 执行结果
type Result struct {
	Answer      string   `json:"answer"`
	Steps       []Step   `json:"steps"`
	ToolsCalled []string `json:"tools_called"`
	Confidence  float64  `json:"confidence"`
}

// Run 运行Agent
func (a *Agent) Run(ctx context.Context, question string) (*Result, error) {
	// 获取可用工具
	tools, err := a.mcpClient.ListTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取工具列表失败: %w", err)
	}

	// 构建系统提示
	systemPrompt := a.buildSystemPrompt(tools)

	// ReAct循环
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
			llms.WithStopWords([]string{"\nObservation:", "\n观察:"}),
		)
		if err != nil {
			return nil, fmt.Errorf("LLM调用失败: %w", err)
		}

		// 解析响应
		step := a.parseResponse(response)
		steps = append(steps, step)

		// 检查是否完成
		if step.Action == "Final Answer" || step.Action == "最终答案" {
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
		steps[len(steps)-1] = step
		toolsCalled = append(toolsCalled, step.Action)

		// 更新scratchpad
		scratchpad += fmt.Sprintf("\n思考: %s\n行动: %s\n行动输入: %s\n观察: %s\n",
			step.Thought, step.Action, step.ActionInput, observation)
	}

	return &Result{
		Answer:      "达到最大步骤数，请尝试更具体的问题",
		Steps:       steps,
		ToolsCalled: toolsCalled,
		Confidence:  0.3,
	}, nil
}

func (a *Agent) buildSystemPrompt(tools []client.Tool) string {
	var toolDescs []string
	for _, tool := range tools {
		toolDescs = append(toolDescs, fmt.Sprintf("- %s: %s", tool.Name, tool.Description))
	}

	return fmt.Sprintf(`你是一个专业的MySQL数据库助手，帮助用户解决数据库问题。

## 可用工具
%s

## 执行规则
1. 按照 思考 -> 行动 -> 行动输入 的格式思考和行动
2. 每次只执行一个工具调用
3. 仔细分析工具返回的观察结果
4. 得出结论时使用 "行动: Final Answer"
5. 给出具体、可操作的建议

## 输出格式
思考: 你的思考过程
行动: 工具名称（或 Final Answer）
行动输入: 工具参数或最终答案`, strings.Join(toolDescs, "\n"))
}

func (a *Agent) buildPrompt(systemPrompt, question, scratchpad string) string {
	return fmt.Sprintf(`%s

## 用户问题
%s

## 执行过程
%s

请继续思考和行动：
思考:`, systemPrompt, question, scratchpad)
}

func (a *Agent) parseResponse(response string) Step {
	step := Step{}

	// 提取思考
	thoughtPatterns := []string{`思考:\s*(.+?)(?:\n行动:|$)`, `Thought:\s*(.+?)(?:\nAction:|$)`}
	for _, pattern := range thoughtPatterns {
		r := regexp.MustCompile(`(?s)` + pattern)
		if matches := r.FindStringSubmatch(response); len(matches) > 1 {
			step.Thought = strings.TrimSpace(matches[1])
			break
		}
	}

	// 提取行动
	actionPatterns := []string{`行动:\s*(.+)`, `Action:\s*(.+)`}
	for _, pattern := range actionPatterns {
		r := regexp.MustCompile(pattern)
		if matches := r.FindStringSubmatch(response); len(matches) > 1 {
			step.Action = strings.TrimSpace(matches[1])
			break
		}
	}

	// 提取行动输入
	inputPatterns := []string{`行动输入:\s*(.+)`, `Action Input:\s*(.+)`}
	for _, pattern := range inputPatterns {
		r := regexp.MustCompile(`(?s)` + pattern)
		if matches := r.FindStringSubmatch(response); len(matches) > 1 {
			step.ActionInput = strings.TrimSpace(matches[1])
			break
		}
	}

	return step
}

func (a *Agent) executeTool(ctx context.Context, toolName, input string) (string, error) {
	args := make(map[string]interface{})

	// 根据工具类型解析参数
	switch toolName {
	case "execute_query", "explain_query":
		args["query"] = input
	case "describe_table", "show_indexes", "show_create_table":
		args["table"] = input
	case "show_variables", "show_status":
		args["pattern"] = input
	case "show_tables":
		if input != "" {
			args["pattern"] = input
		}
	case "process_list":
		args["full"] = true
	default:
		args["input"] = input
	}

	result, err := a.mcpClient.CallTool(ctx, toolName, args)
	if err != nil {
		return "", err
	}

	if len(result.Content) > 0 {
		return result.Content[0].Text, nil
	}
	return "无返回内容", nil
}

