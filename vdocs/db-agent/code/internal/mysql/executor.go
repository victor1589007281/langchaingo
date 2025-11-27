// Package mysql provides MySQL database operations
package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"db-agent/internal/config"
)

// Executor MySQL执行器
type Executor struct {
	db     *sql.DB
	config *config.MySQLConfig
}

// QueryResult 查询结果
type QueryResult struct {
	Columns      []string
	Rows         []map[string]interface{}
	RowsAffected int64
	Duration     time.Duration
}

// NewExecutor 创建MySQL执行器
func NewExecutor(cfg *config.MySQLConfig) (*Executor, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库连接失败: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Hour)

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接测试失败: %w", err)
	}

	return &Executor{
		db:     db,
		config: cfg,
	}, nil
}

// Query 执行查询
func (e *Executor) Query(ctx context.Context, query string) (*QueryResult, error) {
	start := time.Now()

	rows, err := e.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询执行失败: %w", err)
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("获取列名失败: %w", err)
	}

	// 读取结果
	var results []map[string]interface{}
	for rows.Next() {
		// 创建值容器
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("扫描行失败: %w", err)
		}

		// 转换为map
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// 处理[]byte类型
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历结果失败: %w", err)
	}

	return &QueryResult{
		Columns:  columns,
		Rows:     results,
		Duration: time.Since(start),
	}, nil
}

// Exec 执行非查询SQL
func (e *Executor) Exec(ctx context.Context, query string) (*QueryResult, error) {
	start := time.Now()

	result, err := e.db.ExecContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("执行失败: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()

	return &QueryResult{
		RowsAffected: rowsAffected,
		Duration:     time.Since(start),
	}, nil
}

// Ping 测试连接
func (e *Executor) Ping(ctx context.Context) error {
	return e.db.PingContext(ctx)
}

// Close 关闭连接
func (e *Executor) Close() error {
	return e.db.Close()
}

// GetDB 获取底层数据库连接
func (e *Executor) GetDB() *sql.DB {
	return e.db
}

