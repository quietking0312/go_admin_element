// ==================== 权限标识常量 ====================
// 权限格式: 模块:操作
// 示例: user:list, user:create, role:delete
//
// ⚠️ 本文件由 generate_permissions.py 自动生成，请勿手动修改！
//    如需修改权限定义，请编辑 permissions.json 后运行 `make permissions`
// ============================================================

// 用户管理权限
export const PermUserList = 'user:list'  // 用户列表
export const PermUserCreate = 'user:create'  // 创建用户
export const PermUserUpdate = 'user:update'  // 更新用户
export const PermUserDelete = 'user:delete'  // 删除用户

// 角色管理权限
export const PermRoleList = 'role:list'  // 角色列表
export const PermRoleCreate = 'role:create'  // 创建角色
export const PermRoleUpdate = 'role:update'  // 更新角色
export const PermRoleDelete = 'role:delete'  // 删除角色
export const PermRoleAssignMenu = 'role:assign:menu'  // 分配角色菜单
export const PermRoleAssignPerm = 'role:assign:permission'  // 分配角色权限

// 菜单管理权限
export const PermMenuList = 'menu:list'  // 菜单列表
export const PermMenuCreate = 'menu:create'  // 创建菜单
export const PermMenuUpdate = 'menu:update'  // 更新菜单
export const PermMenuDelete = 'menu:delete'  // 删除菜单

// 日志管理权限
export const PermLogList = 'log:list'  // 日志列表
export const PermLogDelete = 'log:delete'  // 删除日志
export const PermLogClear = 'log:clear'  // 清空日志
export const PermLogExport = 'log:export'  // 导出日志

// 系统管理权限（超级管理员）
export const PermAdmin = 'admin'  // 超级管理员权限（拥有所有权限）
export const PermAll = '*'  // 通配符权限

// 受保护权限列表（前端分配角色时禁止取消勾选）
export const ProtectedPermissions = [
  PermLogDelete,
  PermLogClear,
  PermAdmin,
  PermAll,
]

// 检查权限是否受保护
export function isProtectedPermission(permission: string): boolean {
  return ProtectedPermissions.includes(permission)
}

// 所有权限列表
export const AllPermissions = [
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
]
