// Package auth provides authentication and authorization
package auth

import (
	"context"
	"strings"
)

// Permission 权限类型
type Permission string

const (
	PermQueryRead   Permission = "query:read"
	PermQueryWrite  Permission = "query:write"
	PermSchemaRead  Permission = "schema:read"
	PermSchemaWrite Permission = "schema:write"
	PermAdminStatus Permission = "admin:status"
	PermAdminKill   Permission = "admin:kill"
	PermAdminVar    Permission = "admin:variable"
)

// Role 角色类型
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDBA       Role = "dba"
	RoleDeveloper Role = "developer"
	RoleReadOnly  Role = "readonly"
	RoleMonitor   Role = "monitor"
)

// 角色权限映射
var rolePermissions = map[Role][]Permission{
	RoleAdmin: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead, PermSchemaWrite,
		PermAdminStatus, PermAdminKill, PermAdminVar,
	},
	RoleDBA: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead, PermSchemaWrite,
		PermAdminStatus,
	},
	RoleDeveloper: {
		PermQueryRead, PermQueryWrite,
		PermSchemaRead,
	},
	RoleReadOnly: {
		PermQueryRead,
		PermSchemaRead,
	},
	RoleMonitor: {
		PermQueryRead,
		PermAdminStatus,
	},
}

// 工具权限映射
var toolPermissions = map[string]Permission{
	"execute_query":      PermQueryRead,
	"explain_query":      PermQueryRead,
	"show_tables":        PermSchemaRead,
	"describe_table":     PermSchemaRead,
	"show_indexes":       PermSchemaRead,
	"show_create_table":  PermSchemaRead,
	"slow_queries":       PermAdminStatus,
	"process_list":       PermAdminStatus,
	"show_variables":     PermAdminStatus,
	"show_status":        PermAdminStatus,
	"innodb_status":      PermAdminStatus,
	"kill_process":       PermAdminKill,
	"set_variable":       PermAdminVar,
}

// RBACManager RBAC管理器
type RBACManager struct {
	userRoles map[string]Role
}

// NewRBACManager 创建RBAC管理器
func NewRBACManager(userRoles map[string]string) *RBACManager {
	roles := make(map[string]Role)
	for token, role := range userRoles {
		roles[token] = Role(role)
	}
	return &RBACManager{userRoles: roles}
}

// GetRole 获取用户角色
func (m *RBACManager) GetRole(token string) (Role, bool) {
	role, ok := m.userRoles[token]
	return role, ok
}

// HasPermission 检查权限
func (m *RBACManager) HasPermission(role Role, perm Permission) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	for _, p := range perms {
		if p == perm {
			return true
		}
	}
	return false
}

// CanAccessTool 检查工具访问权限
func (m *RBACManager) CanAccessTool(role Role, toolName string) bool {
	requiredPerm, ok := toolPermissions[toolName]
	if !ok {
		return false
	}
	return m.HasPermission(role, requiredPerm)
}

// CanExecuteSQL 检查SQL操作权限
func (m *RBACManager) CanExecuteSQL(role Role, sql string) (bool, string) {
	sqlUpper := strings.ToUpper(strings.TrimSpace(sql))

	// SELECT / SHOW / DESCRIBE / EXPLAIN
	if strings.HasPrefix(sqlUpper, "SELECT") ||
		strings.HasPrefix(sqlUpper, "SHOW") ||
		strings.HasPrefix(sqlUpper, "DESCRIBE") ||
		strings.HasPrefix(sqlUpper, "EXPLAIN") {
		if m.HasPermission(role, PermQueryRead) {
			return true, ""
		}
		return false, "没有读取权限"
	}

	// DML
	if strings.HasPrefix(sqlUpper, "INSERT") ||
		strings.HasPrefix(sqlUpper, "UPDATE") ||
		strings.HasPrefix(sqlUpper, "DELETE") {
		if m.HasPermission(role, PermQueryWrite) {
			return true, ""
		}
		return false, "没有写入权限"
	}

	// DDL
	if strings.HasPrefix(sqlUpper, "CREATE") ||
		strings.HasPrefix(sqlUpper, "ALTER") ||
		strings.HasPrefix(sqlUpper, "DROP") ||
		strings.HasPrefix(sqlUpper, "TRUNCATE") {
		if m.HasPermission(role, PermSchemaWrite) {
			return true, ""
		}
		return false, "没有Schema写入权限"
	}

	// 其他命令默认需要管理员权限
	if role == RoleAdmin {
		return true, ""
	}
	return false, "需要管理员权限"
}

// 上下文key
type contextKey string

const (
	ContextKeyToken contextKey = "token"
	ContextKeyRole  contextKey = "role"
)

// RoleFromContext 从上下文获取角色
func RoleFromContext(ctx context.Context) (Role, bool) {
	role, ok := ctx.Value(ContextKeyRole).(Role)
	return role, ok
}

// ContextWithRole 设置角色到上下文
func ContextWithRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, ContextKeyRole, role)
}

