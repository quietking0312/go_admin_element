// Auto-generated TypeScript types from protobuf

// Generated at: 2026-04-05 19:40:56.131471

export enum ResponseCode {
  CODE_SUCCESS = 0,
  CODE_ERROR = 1,
  CODE_INVALID_PARAM = 400,
  CODE_UNAUTHORIZED = 401,
  CODE_FORBIDDEN = 403,
  CODE_NOT_FOUND = 404,
  CODE_INTERNAL_ERROR = 500,
  CODE_USER_EXISTS = 1001,
  CODE_ROLE_EXISTS = 1002,
  CODE_MENU_EXISTS = 1003,
}

export interface CommonResponse {
  code?: number;
  message?: string;
}

export interface PageInfo {
  page?: number;
  pageSize?: number;
  total?: number;
}

export interface CreateUserRequest {
  username?: string;
  password?: string;
  nickname?: string;
  email?: string;
  phone?: string;
  avatar?: string;
  roleId?: number;
  status?: number;
}

export interface CreateUserResponse {
  code?: number;
  message?: string;
  data?: UserInfo;
}

export interface UpdateUserRequest {
  id?: number;
  nickname?: string;
  email?: string;
  phone?: string;
  avatar?: string;
  roleId?: number;
  status?: number;
}

export interface UpdateUserResponse {
  code?: number;
  message?: string;
}

export interface GetUserRequest {
  id?: number;
}

export interface GetUserResponse {
  code?: number;
  message?: string;
  data?: UserInfo;
}

export interface DeleteUserRequest {
  id?: number;
}

export interface DeleteUserResponse {
  code?: number;
  message?: string;
}

export interface ListUserRequest {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: number;
}

export interface ListUserResponse {
  code?: number;
  message?: string;
  data?: ListUserData;
}

export interface ListUserData {
  list?: UserInfo[];
  pageInfo?: PageInfo;
}

export interface LoginRequest {
  username?: string;
  password?: string;
}

export interface LoginResponse {
  code?: number;
  message?: string;
  data?: LoginData;
}

export interface LoginData {
  token?: string;
  expiresAt?: number;
  user?: UserInfo;
}

export interface UpdatePasswordRequest {
  oldPassword?: string;
  newPassword?: string;
}

export interface UpdatePasswordResponse {
  code?: number;
  message?: string;
}

export interface UserInfo {
  id?: number;
  username?: string;
  nickname?: string;
  email?: string;
  phone?: string;
  avatar?: string;
  role?: RoleInfo;
  status?: number;
  lastLoginTime?: string;
  createdAt?: string;
}

export interface CreateRoleRequest {
  roleName?: string;
  roleCode?: string;
  description?: string;
  status?: number;
  sortOrder?: number;
  menuIds?: number[];
}

export interface CreateRoleResponse {
  code?: number;
  message?: string;
  data?: RoleInfo;
}

export interface UpdateRoleRequest {
  id?: number;
  roleName?: string;
  roleCode?: string;
  description?: string;
  status?: number;
  sortOrder?: number;
  menuIds?: number[];
}

export interface UpdateRoleResponse {
  code?: number;
  message?: string;
}

export interface GetRoleRequest {
  id?: number;
}

export interface GetRoleResponse {
  code?: number;
  message?: string;
  data?: RoleInfo;
}

export interface DeleteRoleRequest {
  id?: number;
}

export interface DeleteRoleResponse {
  code?: number;
  message?: string;
}

export interface ListRoleRequest {
  page?: number;
  pageSize?: number;
  status?: number;
}

export interface ListRoleResponse {
  code?: number;
  message?: string;
  data?: ListRoleData;
}

export interface ListRoleData {
  list?: RoleInfo[];
  pageInfo?: PageInfo;
}

export interface GetAllRoleResponse {
  code?: number;
  message?: string;
  data?: RoleInfo[];
}

export interface AssignMenusRequest {
  roleId?: number;
  menuIds?: number[];
}

export interface AssignMenusResponse {
  code?: number;
  message?: string;
}

export interface GetRoleMenusRequest {
  roleId?: number;
}

export interface GetRoleMenusResponse {
  code?: number;
  message?: string;
  data?: MenuInfo[];
}

export interface RoleInfo {
  id?: number;
  roleName?: string;
  roleCode?: string;
  description?: string;
  status?: number;
  sortOrder?: number;
  menus?: MenuInfo[];
  createdAt?: string;
}

export interface CreateMenuRequest {
  parentId?: number;
  menuName?: string;
  menuCode?: string;
  path?: string;
  component?: string;
  icon?: string;
  menuType?: number;
  permission?: string;
  sortOrder?: number;
  status?: number;
  isHidden?: boolean;
  isExternal?: boolean;
  externalLink?: string;
  keepAlive?: boolean;
}

export interface CreateMenuResponse {
  code?: number;
  message?: string;
  data?: MenuInfo;
}

export interface UpdateMenuRequest {
  id?: number;
  parentId?: number;
  menuName?: string;
  menuCode?: string;
  path?: string;
  component?: string;
  icon?: string;
  menuType?: number;
  permission?: string;
  sortOrder?: number;
  status?: number;
  isHidden?: boolean;
  isExternal?: boolean;
  externalLink?: string;
  keepAlive?: boolean;
}

export interface UpdateMenuResponse {
  code?: number;
  message?: string;
}

export interface GetMenuRequest {
  id?: number;
}

export interface GetMenuResponse {
  code?: number;
  message?: string;
  data?: MenuInfo;
}

export interface DeleteMenuRequest {
  id?: number;
}

export interface DeleteMenuResponse {
  code?: number;
  message?: string;
}

export interface ListMenuRequest {
  menuType?: number;
  status?: number;
}

export interface ListMenuResponse {
  code?: number;
  message?: string;
  data?: MenuInfo[];
}

export interface GetMenuTreeResponse {
  code?: number;
  message?: string;
  data?: MenuInfo[];
}

export interface MenuInfo {
  id?: number;
  parentId?: number;
  menuName?: string;
  menuCode?: string;
  path?: string;
  component?: string;
  icon?: string;
  menuType?: number;
  permission?: string;
  sortOrder?: number;
  status?: number;
  isHidden?: boolean;
  isExternal?: boolean;
  externalLink?: string;
  keepAlive?: boolean;
  children?: MenuInfo[];
  createdAt?: string;
}

export interface GetUserInfoResponse {
  code?: number;
  message?: string;
  data?: UserInfo;
}

export interface GetUserMenusResponse {
  code?: number;
  message?: string;
  data?: UserMenusData;
}

export interface UserMenusData {
  menus?: MenuInfo[];
  permissions?: string[];
}

export interface UploadFileRequest {
  file?: string;
  filename?: string;
}

export interface UploadFileResponse {
  code?: number;
  message?: string;
  data?: FileData;
}

export interface FileData {
  url?: string;
  filename?: string;
  size?: number;
}
