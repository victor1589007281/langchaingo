// Package audit provides audit logging
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// AuditEvent 审计事件
type AuditEvent struct {
	Timestamp    time.Time              `json:"timestamp"`
	RequestID    string                 `json:"request_id"`
	User         string                 `json:"user"`
	Role         string                 `json:"role"`
	Tool         string                 `json:"tool"`
	Arguments    map[string]interface{} `json:"arguments,omitempty"`
	SQL          string                 `json:"sql,omitempty"`
	Success      bool                   `json:"success"`
	Error        string                 `json:"error,omitempty"`
	Duration     time.Duration          `json:"duration_ms"`
	RowsAffected int64                  `json:"rows_affected,omitempty"`
	ClientIP     string                 `json:"client_ip,omitempty"`
}

// AuditLogger 审计日志接口
type AuditLogger interface {
	Log(ctx context.Context, event *AuditEvent) error
	Query(ctx context.Context, filter *AuditFilter) ([]AuditEvent, error)
	Close() error
}

// AuditFilter 审计日志过滤器
type AuditFilter struct {
	StartTime time.Time
	EndTime   time.Time
	User      string
	Tool      string
	Success   *bool
	Limit     int
}

// FileAuditLogger 文件审计日志
type FileAuditLogger struct {
	file   *os.File
	mu     sync.Mutex
	events []AuditEvent
}

// NewFileAuditLogger 创建文件审计日志
func NewFileAuditLogger(path string) (*FileAuditLogger, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &FileAuditLogger{
		file:   file,
		events: make([]AuditEvent, 0, 10000),
	}, nil
}

// Log 记录审计事件
func (l *FileAuditLogger) Log(ctx context.Context, event *AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	if _, err := l.file.WriteString(string(data) + "\n"); err != nil {
		return err
	}

	// 保存到内存（用于查询）
	l.events = append(l.events, *event)
	if len(l.events) > 100000 {
		l.events = l.events[50000:]
	}

	return nil
}

// Query 查询审计日志
func (l *FileAuditLogger) Query(ctx context.Context, filter *AuditFilter) ([]AuditEvent, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	var results []AuditEvent

	for _, event := range l.events {
		if !filter.StartTime.IsZero() && event.Timestamp.Before(filter.StartTime) {
			continue
		}
		if !filter.EndTime.IsZero() && event.Timestamp.After(filter.EndTime) {
			continue
		}
		if filter.User != "" && event.User != filter.User {
			continue
		}
		if filter.Tool != "" && event.Tool != filter.Tool {
			continue
		}
		if filter.Success != nil && event.Success != *filter.Success {
			continue
		}

		results = append(results, event)

		if filter.Limit > 0 && len(results) >= filter.Limit {
			break
		}
	}

	return results, nil
}

// Close 关闭日志
func (l *FileAuditLogger) Close() error {
	return l.file.Close()
}

// SanitizeArgs 敏感参数脱敏
func SanitizeArgs(args map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range args {
		if k == "password" || k == "secret" || k == "token" {
			result[k] = "***"
		} else {
			result[k] = v
		}
	}
	return result
}

// NopAuditLogger 空审计日志（用于禁用审计时）
type NopAuditLogger struct{}

func (NopAuditLogger) Log(ctx context.Context, event *AuditEvent) error { return nil }
func (NopAuditLogger) Query(ctx context.Context, filter *AuditFilter) ([]AuditEvent, error) {
	return nil, nil
}
func (NopAuditLogger) Close() error { return nil }

// LogWithContext 使用上下文信息记录日志
func LogWithContext(logger AuditLogger, ctx context.Context, tool string, args map[string]interface{}, err error, duration time.Duration) {
	event := &AuditEvent{
		Timestamp: time.Now(),
		Tool:      tool,
		Arguments: SanitizeArgs(args),
		Success:   err == nil,
		Duration:  duration,
	}

	if requestID, ok := ctx.Value("request_id").(string); ok {
		event.RequestID = requestID
	}
	if user, ok := ctx.Value("token").(string); ok {
		event.User = user
	}
	if role, ok := ctx.Value("role").(string); ok {
		event.Role = role
	}
	if clientIP, ok := ctx.Value("client_ip").(string); ok {
		event.ClientIP = clientIP
	}
	if sql, ok := args["query"].(string); ok {
		event.SQL = sql
	}
	if err != nil {
		event.Error = err.Error()
	}

	go func() {
		if logErr := logger.Log(context.Background(), event); logErr != nil {
			fmt.Printf("审计日志记录失败: %v\n", logErr)
		}
	}()
}

