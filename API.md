# API 文档

> 本文档由 `gen_api_doc.py` 自动生成


## AUTH


### 🔒 `GET` /api/v1/auth/info

**描述**: GetUserInfo 获取当前登录用户信息


### 🌐 `POST` /api/v1/auth/login

**描述**: Login 用户登录


### 🔒 `GET` /api/v1/auth/menus

**描述**: GetUserMenus 获取当前登录用户的菜单和权限


## DEMO


### 🔒 `PUT` /api/v1/demo/:id


### 🔒 `DELETE` /api/v1/demo/:id


### 🔒 `GET` /api/v1/demo/export


### 🔒 `GET` /api/v1/demo/files


### 🔒 `GET` /api/v1/demo/list


### 🔒 `POST` /api/v1/demo/upload


## LOGS


### 🔒 `GET` /api/v1/logs/:id


### 🔒 `GET` /api/v1/logs/list


### 🔒 `GET` /api/v1/logs/options


## MENU


### 🔒 `GET` /api/v1/menu/:id

**描述**: GetByID 根据ID获取菜单


### 🔒 `PUT` /api/v1/menu/:id

**描述**: Update 更新菜单


### 🔒 `DELETE` /api/v1/menu/:id

**描述**: Delete 删除菜单


### 🔒 `POST` /api/v1/menu/create

**描述**: Create 创建菜单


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

**请求体** (`匿名结构体`):

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| permission | string | 是 | - |


### 🔒 `POST` /api/v1/user/create

**描述**: Create 创建用户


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
