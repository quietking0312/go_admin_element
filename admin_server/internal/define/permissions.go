package define

// ==================== 权限标识常量 ====================
// 权限格式: 模块:操作
// 示例: user:list, user:create, role:delete
//
// ⚠️ 本文件由 generate_permissions.py 自动生成，请勿手动修改！
//    如需修改权限定义，请编辑 permissions.json 后运行 `make permissions`
// ============================================================

// 用户管理权限
const (
	// PermUserList 用户列表
	PermUserList = "user:list"
	// PermUserCreate 创建用户
	PermUserCreate = "user:create"
	// PermUserUpdate 更新用户
	PermUserUpdate = "user:update"
	// PermUserDelete 删除用户
	PermUserDelete = "user:delete"
)

// 角色管理权限
const (
	// PermRoleList 角色列表
	PermRoleList = "role:list"
	// PermRoleCreate 创建角色
	PermRoleCreate = "role:create"
	// PermRoleUpdate 更新角色
	PermRoleUpdate = "role:update"
	// PermRoleDelete 删除角色
	PermRoleDelete = "role:delete"
	// PermRoleAssignMenu 分配角色菜单
	PermRoleAssignMenu = "role:assign:menu"
	// PermRoleAssignPerm 分配角色权限
	PermRoleAssignPerm = "role:assign:permission"
)

// 菜单管理权限
const (
	// PermMenuList 菜单列表
	PermMenuList = "menu:list"
	// PermMenuCreate 创建菜单
	PermMenuCreate = "menu:create"
	// PermMenuUpdate 更新菜单
	PermMenuUpdate = "menu:update"
	// PermMenuDelete 删除菜单
	PermMenuDelete = "menu:delete"
)

// 日志管理权限
const (
	// PermLogList 日志列表
	PermLogList = "log:list"
	// PermLogDelete 删除日志
	PermLogDelete = "log:delete"
	// PermLogClear 清空日志
	PermLogClear = "log:clear"
	// PermLogExport 导出日志
	PermLogExport = "log:export"
)

// 系统管理权限（超级管理员）
const (
	// PermAdmin 超级管理员权限（拥有所有权限）
	PermAdmin = "admin"
	// PermAll 通配符权限
	PermAll = "*"
)

// ==================== 受保护的权限 ====================
// 这些权限不能通过前端分配，只能通过数据库直接配置

// ProtectedPermissions 受保护权限列表
var ProtectedPermissions = []string{
	PermLogDelete,
	PermLogClear,
	PermAdmin,
	PermAll,
}

// IsProtectedPermission 检查权限是否受保护
func IsProtectedPermission(permission string) bool {
	for _, p := range ProtectedPermissions {
		if p == permission {
			return true
		}
	}
	return false
}

// ==================== 权限分组 ====================

// UserPermissions 用户管理相关权限
var UserPermissions = []string{
	PermUserList,
	PermUserCreate,
	PermUserUpdate,
	PermUserDelete,
}

// RolePermissions 角色管理相关权限
var RolePermissions = []string{
	PermRoleList,
	PermRoleCreate,
	PermRoleUpdate,
	PermRoleDelete,
	PermRoleAssignMenu,
	PermRoleAssignPerm,
}

// MenuPermissions 菜单管理相关权限
var MenuPermissions = []string{
	PermMenuList,
	PermMenuCreate,
	PermMenuUpdate,
	PermMenuDelete,
}

// LogPermissions 日志管理相关权限
var LogPermissions = []string{
	PermLogList,
	PermLogDelete,
	PermLogClear,
	PermLogExport,
}

// AllPermissions 所有权限列表
var AllPermissions = []string{
	PermUserList,
	PermUserCreate,
	PermUserUpdate,
	PermUserDelete,
	PermRoleList,
	PermRoleCreate,
	PermRoleUpdate,
	PermRoleDelete,
	PermRoleAssignMenu,
	PermRoleAssignPerm,
	PermMenuList,
	PermMenuCreate,
	PermMenuUpdate,
	PermMenuDelete,
	PermLogList,
	PermLogDelete,
	PermLogClear,
	PermLogExport,
	PermAdmin,
	PermAll,
}
