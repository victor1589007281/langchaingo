package tools

import (
	"context"
	"fmt"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// RegisterMonitorTools 注册监控工具
func RegisterMonitorTools(registry *Registry, executor *mysql.Executor) {
	// 慢查询
	registry.Register(api.Tool{
		Name:        "slow_queries",
		Description: "获取慢查询日志（需要开启log_output=TABLE）",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"limit": {
					Type:        "integer",
					Description: "返回数量限制，默认20",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		limit := 20
		if l, ok := args["limit"].(float64); ok {
			limit = int(l)
		}

		query := fmt.Sprintf(`SELECT 
			start_time, user_host, query_time, lock_time, 
			rows_sent, rows_examined, sql_text 
		FROM mysql.slow_log 
		ORDER BY start_time DESC 
		LIMIT %d`, limit)

		result, err := executor.Query(ctx, query)
		if err != nil {
			// 如果表不存在，显示配置
			configResult, configErr := executor.Query(ctx, "SHOW VARIABLES LIKE 'slow_query%'")
			if configErr != nil {
				return ErrorResult(err), nil
			}
			return &api.CallToolResult{
				Content: []api.Content{{
					Type: "text",
					Text: fmt.Sprintf("无法访问慢日志表: %v\n\n慢查询配置:\n%s",
						err, FormatQueryResult(configResult)),
				}},
			}, nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// 进程列表
	registry.Register(api.Tool{
		Name:        "process_list",
		Description: "显示当前MySQL进程列表",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"full": {
					Type:        "boolean",
					Description: "是否显示完整SQL",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW PROCESSLIST"
		if full, ok := args["full"].(bool); ok && full {
			query = "SHOW FULL PROCESSLIST"
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// 系统状态
	registry.Register(api.Tool{
		Name:        "show_status",
		Description: "显示MySQL服务器状态变量",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"pattern": {
					Type:        "string",
					Description: "变量名模式，如 'Innodb%'",
				},
				"global": {
					Type:        "boolean",
					Description: "是否显示全局状态",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW STATUS"
		if global, ok := args["global"].(bool); ok && global {
			query = "SHOW GLOBAL STATUS"
		}
		if pattern, ok := args["pattern"].(string); ok && pattern != "" {
			query += fmt.Sprintf(" LIKE '%s'", pattern)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// 系统变量
	registry.Register(api.Tool{
		Name:        "show_variables",
		Description: "显示MySQL系统变量",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"pattern": {
					Type:        "string",
					Description: "变量名模式",
				},
				"global": {
					Type:        "boolean",
					Description: "是否显示全局变量",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW VARIABLES"
		if global, ok := args["global"].(bool); ok && global {
			query = "SHOW GLOBAL VARIABLES"
		}
		if pattern, ok := args["pattern"].(string); ok && pattern != "" {
			query += fmt.Sprintf(" LIKE '%s'", pattern)
		}

		result, err := executor.Query(ctx, query)
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// InnoDB状态
	registry.Register(api.Tool{
		Name:        "innodb_status",
		Description: "显示InnoDB引擎状态",
		InputSchema: api.InputSchema{
			Type:       "object",
			Properties: map[string]api.Property{},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		result, err := executor.Query(ctx, "SHOW ENGINE INNODB STATUS")
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})
}

