# API 文档

> 本文档由 `gen_api_doc.py` 自动生成


## AUTH


### 🔒 `GET` /api/v1/auth/info

**描述**: GetUserInfo 获取当前登录用户信息

**响应示例**:

```go
gin.H{
"code":    0,
		"message": "获取成功",
		"data": gin.H{
			"id":          user.ID,
			"username":    user.Username,
			"nickname":    user.Nickname,
			"email":       user.Email,
			"phone":       user.Phone,
			"avatar":      user.Avatar,
			"roles":       roles,
			"permissions": permissions,
		},
}
```


### 🌐 `POST` /api/v1/auth/login

**描述**: Login 用户登录


### 🔒 `GET` /api/v1/auth/menus

**描述**: GetUserMenus 获取当前登录用户的菜单和权限


## MENU


### 🔒 `GET` /api/v1/menu/:id

**描述**: GetByID 根据ID获取菜单


### 🔒 `PUT` /api/v1/menu/:id

**描述**: Update 更新菜单


### 🔒 `DELETE` /api/v1/menu/:id

**描述**: Delete 删除菜单


### 🔒 `POST` /api/v1/menu/create

**描述**: Create 创建菜单

**请求体** (`service.CreateMenuRequest`):

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| parent_id | uint64 | 否 | - |
| menu_name | string | 是 |  约束: required,max=50 |
| menu_code | string (可选) | 否 | - |
| path | string (可选) | 否 | - |
| component | string (可选) | 否 | - |
| icon | string (可选) | 否 | - |
| menu_type | int8 | 是 |  约束: required,oneof= |
| permission | string (可选) | 否 | - |
| sort_order | int | 否 | - |
| status | int8 | 否 | - |
| is_hidden | int8 | 否 | - |
| is_external | int8 | 否 | - |
| external_link | string (可选) | 否 | - |
| keep_alive | int8 | 否 | - |

**响应示例**:

```go
gin.H{
"code":    0,
		"message": "创建成功",
		"data":    menu,
}
```


### 🔒 `GET` /api/v1/menu/list

**描述**: List 获取菜单列表


### 🔒 `GET` /api/v1/menu/tree

**描述**: GetTree 获取菜单树


### 🔒 `GET` /api/v1/menu/types

**描述**: GetMenuTypes 获取菜单类型


## ROLE


### 🔒 `GET` /api/v1/role/:id

**描述**: GetByID 根据ID获取角色


### 🔒 `PUT` /api/v1/role/:id

**描述**: Update 更新角色


### 🔒 `DELETE` /api/v1/role/:id

**描述**: Delete 删除角色


### 🔒 `GET` /api/v1/role/:id/menus

**描述**: GetMenus 获取角色的菜单权限


### 🔒 `PUT` /api/v1/role/:id/menus

**描述**: AssignMenus 分配菜单权限


### 🔒 `GET` /api/v1/role/:id/permissions

**描述**: GetPermissions 获取角色的权限标识


### 🔒 `GET` /api/v1/role/all

**描述**: GetAll 获取所有角色（下拉选择用）


### 🔒 `POST` /api/v1/role/create

**描述**: Create 创建角色

**请求体** (`service.CreateRoleRequest`):

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| role_name | string | 是 |  约束: required,max=50 |
| role_code | string | 是 |  约束: required,max=50 |
| description | string (可选) | 否 | - |
| status | int8 | 否 | - |
| sort_order | int | 否 | - |
| menu_ids | []uint64 | 否 | - |

**响应示例**:

```go
gin.H{
"code":    0,
		"message": "创建成功",
		"data":    role,
}
```


### 🔒 `GET` /api/v1/role/list

**描述**: List 获取角色列表


## USER


### 🔒 `GET` /api/v1/user/:id

**描述**: GetByID 根据ID获取用户


### 🔒 `PUT` /api/v1/user/:id

**描述**: Update 更新用户


### 🔒 `DELETE` /api/v1/user/:id

**描述**: Delete 删除用户


### 🔒 `POST` /api/v1/user/check-permission

**描述**: CheckPermission 检查权限


### 🔒 `POST` /api/v1/user/create

**描述**: Create 创建用户

**请求体** (`service.CreateUserRequest`):

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| username | string | 是 |  约束: required,min=3,max=50 |
| password | string | 是 |  约束: required,min=6,max=100 |
| nickname | string (可选) | 否 | - |
| email | string (可选) | 否 | - |
| phone | string (可选) | 否 | - |
| avatar | string (可选) | 否 | - |
| role_id | uint64 (可选) | 否 | - |
| status | int8 | 否 | - |

**响应示例**:

```go
gin.H{
"code":    0,
		"message": "创建成功",
		"data":    user,
}
```


### 🔒 `GET` /api/v1/user/list

**描述**: List 获取用户列表


### 🔒 `GET` /api/v1/user/menus

**描述**: GetUserMenus 获取当前用户的菜单


### 🔒 `PUT` /api/v1/user/password

**描述**: UpdatePassword 修改密码


### 🔒 `GET` /api/v1/user/permissions

**描述**: GetUserPermissions 获取当前用户的权限


### 🔒 `GET` /api/v1/user/profile

**描述**: GetProfile 获取当前用户信息
