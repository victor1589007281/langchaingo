// Package tools provides MCP tool implementations
package tools

import (
	"context"
	"sync"

	"db-agent/api"
)

// ToolFunc 工具处理函数
type ToolFunc func(ctx context.Context, args map[string]interface{}) (*api.CallToolResult, error)

// RegisteredTool 已注册的工具
type RegisteredTool struct {
	Definition api.Tool
	Handler    ToolFunc
}

// Registry 工具注册表
type Registry struct {
	tools map[string]*RegisteredTool
	mu    sync.RWMutex
}

// NewRegistry 创建工具注册表
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]*RegisteredTool),
	}
}

// Register 注册工具
func (r *Registry) Register(tool api.Tool, handler ToolFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name] = &RegisteredTool{
		Definition: tool,
		Handler:    handler,
	}
}

// Get 获取工具
func (r *Registry) Get(name string) (*RegisteredTool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

// List 列出所有工具
func (r *Registry) List() []api.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]api.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t.Definition)
	}
	return tools
}

// Count 工具数量
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tools)
}

