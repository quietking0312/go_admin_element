// 通用响应类型
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 分页响应类型
export interface PageResponse<T = unknown> {
  list: T[]
  total: number
  page: number
  page_size: number
}

// 分页请求参数
export interface PageParams {
  page?: number
  page_size?: number
}

// 用户类型
export interface User {
  id: number
  username: string
  nickname?: string
  email?: string
  phone?: string
  avatar?: string
  role_id?: number
  status: number
  last_login_time?: string
  last_login_ip?: string
  created_at: string
  updated_at: string
  role?: Role
}

// 角色类型
export interface Role {
  id: number
  role_name: string
  role_code: string
  description?: string
  status: number
  sort_order: number
  created_at: string
  updated_at: string
  menus?: Menu[]
}

// 菜单类型
export interface Menu {
  id: number
  parent_id: number
  menu_name: string
  menu_code?: string
  path?: string
  component?: string
  icon?: string
  menu_type: number
  permission?: string
  sort_order: number
  status: number
  is_hidden: number
  is_external: number
  external_link?: string
  keep_alive: number
  created_at: string
  updated_at: string
  children?: Menu[]
  disabled?: boolean // 前端使用的禁用标记（不在数据库中）
}

// 登录请求
export interface LoginRequest {
  username: string
  password: string
}

// 登录响应
export interface LoginResponse {
  user: User
  token: string
  expires_at: string
}

// 用户信息（包含权限）
export interface UserInfo {
  id: number
  username: string
  nickname?: string
  email?: string
  phone?: string
  avatar?: string
  roles: string[]
  permissions: string[]
}

// 用户菜单和权限响应
export interface UserMenusResponse {
  menus: Menu[]
  permissions: string[]
}

// 操作日志类型
export interface OperationLog {
  id: number
  user_id?: number
  username?: string
  module?: string
  action?: string
  description?: string
  request_method?: string
  request_url?: string
  request_params?: string
  response_data?: string
  ip?: string
  ip_location?: string
  user_agent?: string
  execute_time?: number
  status: number
  error_msg?: string
  created_at: string
}

// 操作日志查询参数
export interface OperationLogQueryParams extends PageParams {
  username?: string
  module?: string
  action?: string
  status?: number
  user_id?: number
  start_time?: string
  end_time?: string
}

// 操作日志筛选选项
export interface OperationLogOptions {
  modules: string[]
  actions: string[]
}
