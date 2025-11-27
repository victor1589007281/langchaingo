// Package config provides configuration management
package config

import (
	"github.com/spf13/viper"
)

// Config 全局配置
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Auth      AuthConfig      `mapstructure:"auth"`
	Audit     AuditConfig     `mapstructure:"audit"`
	Security  SecurityConfig  `mapstructure:"security"`
	LLM       LLMConfig       `mapstructure:"llm"`
	Knowledge KnowledgeConfig `mapstructure:"knowledge"`
	Agent     AgentConfig     `mapstructure:"agent"`
	MCP       MCPConfig       `mapstructure:"mcp"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // http, stdio
}

// MySQLConfig MySQL配置
type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled bool              `mapstructure:"enabled"`
	Type    string            `mapstructure:"type"` // token, jwt
	Users   map[string]string `mapstructure:"users"`
}

// AuditConfig 审计配置
type AuditConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	StorageType string `mapstructure:"storage_type"`
	FilePath    string `mapstructure:"file_path"`
	Retention   int    `mapstructure:"retention_days"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	DangerousOps DangerousOpsConfig `mapstructure:"dangerous_ops"`
	QueryLimits  QueryLimitsConfig  `mapstructure:"query_limits"`
}

// DangerousOpsConfig 危险操作配置
type DangerousOpsConfig struct {
	BlockDrop     bool `mapstructure:"block_drop"`
	BlockTruncate bool `mapstructure:"block_truncate"`
	RequireWhere  bool `mapstructure:"require_where"`
}

// QueryLimitsConfig 查询限制配置
type QueryLimitsConfig struct {
	MaxRows    int `mapstructure:"max_rows"`
	MaxTimeout int `mapstructure:"max_timeout"`
}

// LLMConfig LLM配置
type LLMConfig struct {
	Provider    string  `mapstructure:"provider"`
	Model       string  `mapstructure:"model"`
	BaseURL     string  `mapstructure:"base_url"`
	Temperature float64 `mapstructure:"temperature"`
	MaxTokens   int     `mapstructure:"max_tokens"`
}

// KnowledgeConfig 知识库配置
type KnowledgeConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	ChromaPath string `mapstructure:"chroma_path"`
	Collection string `mapstructure:"collection"`
}

// AgentConfig Agent配置
type AgentConfig struct {
	MaxSteps int    `mapstructure:"max_steps"`
	Timeout  string `mapstructure:"timeout"`
}

// MCPConfig MCP配置
type MCPConfig struct {
	URL   string `mapstructure:"url"`
	Token string `mapstructure:"token"`
}

// Load 加载配置文件
func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// LoadWithDefaults 加载配置并设置默认值
func LoadWithDefaults(path string) (*Config, error) {
	// 设置默认值
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "http")
	viper.SetDefault("mysql.port", 3306)
	viper.SetDefault("mysql.max_open_conns", 10)
	viper.SetDefault("mysql.max_idle_conns", 5)
	viper.SetDefault("auth.enabled", false)
	viper.SetDefault("audit.enabled", true)
	viper.SetDefault("security.query_limits.max_rows", 10000)
	viper.SetDefault("security.query_limits.max_timeout", 30)
	viper.SetDefault("llm.provider", "ollama")
	viper.SetDefault("llm.model", "qwen2.5:7b-instruct")
	viper.SetDefault("llm.base_url", "http://localhost:11434")
	viper.SetDefault("llm.temperature", 0.3)
	viper.SetDefault("llm.max_tokens", 2000)
	viper.SetDefault("agent.max_steps", 10)
	viper.SetDefault("agent.timeout", "60s")

	return Load(path)
}

