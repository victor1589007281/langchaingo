#!/bin/bash
# API 测试脚本

MCP_URL="http://localhost:8080"
AGENT_URL="http://localhost:8081"

echo "==================================="
echo "MySQL DB Agent API 测试"
echo "==================================="

# 检查MCP Server
echo ""
echo "1. 检查 MCP Server 健康状态..."
curl -s "$MCP_URL/health" | jq .

# 列出工具
echo ""
echo "2. 列出可用工具..."
curl -s -X POST "$MCP_URL/mcp" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"tools/list","id":1}' | jq .

# 测试工具调用
echo ""
echo "3. 测试 show_tables 工具..."
curl -s -X POST "$MCP_URL/mcp" \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc":"2.0",
    "method":"tools/call",
    "params":{
      "name":"show_tables",
      "arguments":{}
    },
    "id":2
  }' | jq .

# 检查Agent
echo ""
echo "4. 检查 Agent 健康状态..."
curl -s "$AGENT_URL/health" | jq .

# 测试Agent聊天
echo ""
echo "5. 测试 Agent 聊天..."
curl -s -X POST "$AGENT_URL/chat" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "请列出数据库中的所有表"
  }' | jq .

echo ""
echo "==================================="
echo "测试完成"
echo "==================================="

