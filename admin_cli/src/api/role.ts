import { http } from '@/utils/request'
import type { ApiResponse, PageResponse, PageParams, Role, Menu } from './types'

// 获取角色列表
export function getRoleList(params: PageParams & { status?: number }) {
  return http.get<PageResponse<Role>>('/api/v1/role/list', { params })
}

// 获取所有角色（下拉选择用）
export function getAllRoles() {
  return http.get<Role[]>('/api/v1/role/all')
}

// 获取角色信息
export function getRoleById(id: number) {
  return http.get<Role>(`/api/v1/role/${id}`)
}

// 创建角色
export function createRole(data: Partial<Role> & { menu_ids?: number[] }) {
  return http.post<Role>('/api/v1/role/create', data)
}

// 更新角色
export function updateRole(id: number, data: Partial<Role>) {
  return http.put<null>(`/api/v1/role/${id}`, data)
}

// 删除角色
export function deleteRole(id: number) {
  return http.delete<null>(`/api/v1/role/${id}`)
}

// 获取角色的菜单权限
export function getRoleMenus(id: number) {
  return http.get<Menu[]>(`/api/v1/role/${id}/menus`)
}

// 分配菜单权限
export function assignRoleMenus(id: number, menu_ids: number[]) {
  return http.put<null>(`/api/v1/role/${id}/menus`, { menu_ids })
}

// 获取角色的权限标识
export function getRolePermissions(id: number) {
  return http.get<string[]>(`/api/v1/role/${id}/permissions`)
}
