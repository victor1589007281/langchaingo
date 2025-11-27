// Package client provides MCP client implementation
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"db-agent/api"
)

// MCPClient MCP客户端
type MCPClient struct {
	baseURL string
	token   string
	client  *http.Client
}

// Tool 工具定义
type Tool struct {
	Name        string
	Description string
}

// NewMCPClient 创建MCP客户端
func NewMCPClient(baseURL, token string) (*MCPClient, error) {
	return &MCPClient{
		baseURL: baseURL,
		token:   token,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

// ListTools 列出可用工具
func (c *MCPClient) ListTools(ctx context.Context) ([]Tool, error) {
	req := api.MCPRequest{
		JSONRPC: "2.0",
		Method:  api.MethodListTools,
		ID:      1,
	}

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("MCP错误: %s", resp.Error.Message)
	}

	// 解析结果
	resultMap, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("无效的响应格式")
	}

	toolsRaw, ok := resultMap["tools"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("无效的工具列表格式")
	}

	var tools []Tool
	for _, t := range toolsRaw {
		toolMap, ok := t.(map[string]interface{})
		if !ok {
			continue
		}
		tools = append(tools, Tool{
			Name:        toolMap["name"].(string),
			Description: toolMap["description"].(string),
		})
	}

	return tools, nil
}

// CallTool 调用工具
func (c *MCPClient) CallTool(ctx context.Context, name string, args map[string]interface{}) (*api.CallToolResult, error) {
	params := api.CallToolParams{
		Name:      name,
		Arguments: args,
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	req := api.MCPRequest{
		JSONRPC: "2.0",
		Method:  api.MethodCallTool,
		Params:  paramsJSON,
		ID:      time.Now().UnixNano(),
	}

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("MCP错误: %s", resp.Error.Message)
	}

	// 解析结果
	resultJSON, err := json.Marshal(resp.Result)
	if err != nil {
		return nil, err
	}

	var result api.CallToolResult
	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *MCPClient) sendRequest(ctx context.Context, mcpReq api.MCPRequest) (*api.MCPResponse, error) {
	body, err := json.Marshal(mcpReq)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var mcpResp api.MCPResponse
	if err := json.NewDecoder(resp.Body).Decode(&mcpResp); err != nil {
		return nil, err
	}

	return &mcpResp, nil
}

