import { http } from '@/utils/request'
import type { ApiResponse, Menu } from './types'

// 获取菜单列表
export function getMenuList(params?: { menu_type?: number; status?: number }) {
  return http.get<Menu[]>('/api/v1/menu/list', { params })
}

// 获取菜单树
export function getMenuTree() {
  return http.get<Menu[]>('/api/v1/menu/tree')
}

// 获取菜单类型
export function getMenuTypes() {
  return http.get<{ value: number; label: string }[]>('/api/v1/menu/types')
}

// 获取菜单信息
export function getMenuById(id: number) {
  return http.get<Menu>(`/api/v1/menu/${id}`)
}

// 创建菜单
export function createMenu(data: Partial<Menu>) {
  return http.post<Menu>('/api/v1/menu/create', data)
}

// 更新菜单
export function updateMenu(id: number, data: Partial<Menu>) {
  return http.put<null>(`/api/v1/menu/${id}`, data)
}

// 删除菜单
export function deleteMenu(id: number) {
  return http.delete<null>(`/api/v1/menu/${id}`)
}

// 获取当前用户的菜单列表（仅菜单）
export function getCurrentUserMenus() {
  return http.get<Menu[]>('/api/v1/user/menus')
}

// 获取当前用户的权限
export function getUserPermissions() {
  return http.get<string[]>('/api/v1/user/permissions')
}

// 检查权限
export function checkPermission(permission: string) {
  return http.post<{ has_permission: boolean }>('/api/v1/user/check-permission', { permission })
}
