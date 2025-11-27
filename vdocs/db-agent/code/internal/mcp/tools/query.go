package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// RegisterQueryTools 注册查询相关工具
func RegisterQueryTools(registry *Registry, executor *mysql.Executor) {
	// 执行查询
	registry.Register(api.Tool{
		Name:        "execute_query",
		Description: "执行SQL查询，支持SELECT、SHOW等读操作",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"query": {
					Type:        "string",
					Description: "要执行的SQL语句",
				},
				"limit": {
					Type:        "integer",
					Description: "结果限制数量，默认100",
				},
			},
			Required: []string{"query"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query, _ := args["query"].(string)
		limit := 100
		if l, ok := args["limit"].(float64); ok {
			limit = int(l)
		}

		// 添加LIMIT（如果是SELECT且没有LIMIT）
		queryUpper := strings.ToUpper(strings.TrimSpace(query))
		if strings.HasPrefix(queryUpper, "SELECT") && !strings.Contains(queryUpper, "LIMIT") {
			query = fmt.Sprintf("%s LIMIT %d", query, limit)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return ErrorResult(err), nil
		}

		output := FormatQueryResult(result)
		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: output}},
		}, nil
	})

	// EXPLAIN
	registry.Register(api.Tool{
		Name:        "explain_query",
		Description: "分析SQL查询的执行计划",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"query": {
					Type:        "string",
					Description: "要分析的SQL语句",
				},
				"format": {
					Type:        "string",
					Description: "输出格式: traditional, json, tree",
				},
			},
			Required: []string{"query"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query, _ := args["query"].(string)
		format := "traditional"
		if f, ok := args["format"].(string); ok {
			format = f
		}

		var explainQuery string
		switch format {
		case "json":
			explainQuery = fmt.Sprintf("EXPLAIN FORMAT=JSON %s", query)
		case "tree":
			explainQuery = fmt.Sprintf("EXPLAIN FORMAT=TREE %s", query)
		default:
			explainQuery = fmt.Sprintf("EXPLAIN %s", query)
		}

		result, err := executor.Query(ctx, explainQuery)
		if err != nil {
			return ErrorResult(err), nil
		}

		output := FormatQueryResult(result)
		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: output}},
		}, nil
	})
}

// ErrorResult 创建错误结果
func ErrorResult(err error) *api.CallToolResult {
	return &api.CallToolResult{
		Content: []api.Content{{Type: "text", Text: fmt.Sprintf("错误: %v", err)}},
		IsError: true,
	}
}

// FormatQueryResult 格式化查询结果
func FormatQueryResult(result *mysql.QueryResult) string {
	if len(result.Rows) == 0 {
		return fmt.Sprintf("无结果返回 (耗时: %v)", result.Duration)
	}

	data, err := json.MarshalIndent(result.Rows, "", "  ")
	if err != nil {
		return fmt.Sprintf("格式化失败: %v", err)
	}

	return fmt.Sprintf("返回 %d 行 (耗时: %v):\n%s", len(result.Rows), result.Duration, string(data))
}

