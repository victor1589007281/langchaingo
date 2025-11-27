package tools

import (
	"context"
	"fmt"

	"db-agent/api"
	"db-agent/internal/mysql"
)

// RegisterSchemaTools 注册Schema工具
func RegisterSchemaTools(registry *Registry, executor *mysql.Executor) {
	// 显示表列表
	registry.Register(api.Tool{
		Name:        "show_tables",
		Description: "显示数据库中的所有表",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"database": {
					Type:        "string",
					Description: "数据库名称，不填则使用当前数据库",
				},
				"pattern": {
					Type:        "string",
					Description: "表名匹配模式，如 'user%'",
				},
			},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		query := "SHOW TABLES"
		if db, ok := args["database"].(string); ok && db != "" {
			query = fmt.Sprintf("SHOW TABLES FROM %s", db)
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

	// 描述表结构
	registry.Register(api.Tool{
		Name:        "describe_table",
		Description: "显示表的结构信息",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table, _ := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("DESCRIBE %s", table))
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// 显示索引
	registry.Register(api.Tool{
		Name:        "show_indexes",
		Description: "显示表的索引信息",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table, _ := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("SHOW INDEX FROM %s", table))
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})

	// 显示建表语句
	registry.Register(api.Tool{
		Name:        "show_create_table",
		Description: "显示表的CREATE语句",
		InputSchema: api.InputSchema{
			Type: "object",
			Properties: map[string]api.Property{
				"table": {
					Type:        "string",
					Description: "表名",
				},
			},
			Required: []string{"table"},
		},
	}, func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error) {
		table, _ := args["table"].(string)
		result, err := executor.Query(ctx, fmt.Sprintf("SHOW CREATE TABLE %s", table))
		if err != nil {
			return ErrorResult(err), nil
		}

		return &api.CallToolResult{
			Content: []api.Content{{Type: "text", Text: FormatQueryResult(result)}},
		}, nil
	})
}

