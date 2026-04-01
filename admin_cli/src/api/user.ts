import { http } from '@/utils/request'
import type { ApiResponse, PageResponse, PageParams, User, UserInfo, UserMenusResponse, LoginRequest, LoginResponse } from './types'

// 登录
export function login(data: LoginRequest) {
  return http.post<LoginResponse>('/api/v1/auth/login', data)
}

// 获取用户列表
export function getUserList(params: PageParams & { keyword?: string }) {
  return http.get<PageResponse<User>>('/api/v1/user/list', { params })
}

// 获取用户信息
export function getUserById(id: number) {
  return http.get<User>(`/api/v1/user/${id}`)
}

// 创建用户
export function createUser(data: Partial<User> & { password: string }) {
  return http.post<User>('/api/v1/user/create', data)
}

// 更新用户
export function updateUser(id: number, data: Partial<User>) {
  return http.put<null>(`/api/v1/user/${id}`, data)
}

// 删除用户
export function deleteUser(id: number) {
  return http.delete<null>(`/api/v1/user/${id}`)
}

// 获取当前用户信息
export function getProfile() {
  return http.get<User>('/api/v1/user/profile')
}

// 修改密码
export function updatePassword(data: { old_password: string; new_password: string }) {
  return http.put<null>('/api/v1/user/password', data)
}

// 获取当前登录用户信息（包含权限）
export function getUserInfo() {
  return http.get<UserInfo>('/api/v1/auth/info')
}

// 获取当前登录用户的菜单和权限
export function getUserMenus() {
  return http.get<UserMenusResponse>('/api/v1/auth/menus')
}
