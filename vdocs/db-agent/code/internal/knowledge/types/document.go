// Package types provides common types for knowledge base
package types

// Document 文档结构
type Document struct {
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata"`
}

// WithMetadata 添加元数据
func (d *Document) WithMetadata(key, value string) *Document {
	if d.Metadata == nil {
		d.Metadata = make(map[string]string)
	}
	d.Metadata[key] = value
	return d
}

// GetMetadata 获取元数据
func (d *Document) GetMetadata(key string) string {
	if d.Metadata == nil {
		return ""
	}
	return d.Metadata[key]
}

