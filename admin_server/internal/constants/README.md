# Constants 包

后端常量统一管理包，避免魔法字符串和重复定义。

## 目录结构

```
constants/
├── context.go      # Context 相关的键名常量
├── http.go         # HTTP Header、Content-Type 等常量
├── permissions.go  # 权限标识常量
└── index.go        # 包说明文档
```

## 使用方式

### 1. Context 常量

```go
import "admin_server/internal/constants"

// 设置值到 Context
ctx = context.WithValue(ctx, constants.ContextKeyRequestID, "abc123")

// 从 Context 获取值
if v := ctx.Value(constants.ContextKeyRequestID); v != nil {
    requestID := v.(string)
}
```

**可用的 Context Key：**

| 常量 | 值 | 说明 |
|------|-----|------|
| ContextKeyRequestID | "request_id" | 请求ID |
| ContextKeyUserID | "user_id" | 用户ID |
| ContextKeyUsername | "username" | 用户名 |
| ContextKeyRoleID | "role_id" | 角色ID |
| ContextKeyRoles | "roles" | 角色列表 |
| ContextKeyPermissions | "permissions" | 权限列表 |
| ContextKeyClaims | "claims" | JWT Claims |

### 2. 权限常量

```go
import "admin_server/internal/constants"

// 使用权限常量
middleware.RequirePermission(constants.PermLogDelete)

// 检查权限是否受保护
if constants.IsProtectedPermission(permission) {
    // 不能通过前端分配
}
```

**权限分类：**

#### 用户管理
- `PermUserList` - user:list
- `PermUserCreate` - user:create
- `PermUserUpdate` - user:update
- `PermUserDelete` - user:delete

#### 角色管理
- `PermRoleList` - role:list
- `PermRoleCreate` - role:create
- `PermRoleUpdate` - role:update
- `PermRoleDelete` - role:delete
- `PermRoleAssignMenu` - role:assign:menu
- `PermRoleAssignPerm` - role:assign:permission

#### 菜单管理
- `PermMenuList` - menu:list
- `PermMenuCreate` - menu:create
- `PermMenuUpdate` - menu:update
- `PermMenuDelete` - menu:delete

#### 日志管理
- `PermLogList` - log:list
- `PermLogDelete` - log:delete
- `PermLogClear` - log:clear
- `PermLogExport` - log:export

#### 特殊权限
- `PermAdmin` - admin (超级管理员)
- `PermAll` - * (通配符)

### 3. HTTP 常量

```go
import "admin_server/internal/constants"

// 获取 Header
requestID := c.GetHeader(constants.HeaderRequestID)

// 设置 Content-Type
c.Header(constants.HeaderContentType, constants.ContentTypeJSON)
```

**可用的 HTTP 常量：**

#### Header
- `HeaderRequestID` - X-Request-ID
- `HeaderAuthorization` - Authorization
- `HeaderContentType` - Content-Type
- `HeaderPprofKey` - X-Pprof-Key

#### Content-Type
- `ContentTypeJSON` - application/json
- `ContentTypeForm` - application/x-www-form-urlencoded
- `ContentTypeMultipart` - multipart/form-data

#### 分页默认值
- `DefaultPage` - 1
- `DefaultPageSize` - 10
- `MaxPageSize` - 100

#### 菜单类型
- `MenuTypeDir` - 1 (目录)
- `MenuTypeMenu` - 2 (菜单)
- `MenuTypeButton` - 3 (按钮)

## 最佳实践

1. **不要硬编码字符串**：始终使用常量
   ```go
   // 错误
   c.Set("request_id", id)
   
   // 正确
   c.Set(constants.ContextKeyRequestID.String(), id)
   ```

2. **权限检查使用工具函数**：
   ```go
   // 检查是否是受保护权限
   if constants.IsProtectedPermission(perm) {
       return errors.New("permission is protected")
   }
   ```

3. **权限分组使用预定义切片**：
   ```go
   // 检查是否拥有任意用户权限
   for _, perm := range constants.UserPermissions {
       if hasPermission(perm) {
           return true
       }
   }
   ```

## 添加新常量

1. **Context Key**：添加到 `context.go`
   ```go
   ContextKeyNewFeature ContextKey = "new_feature"
   ```

2. **权限**：添加到 `permissions.go`
   ```go
   PermNewFeature = "module:action"
   ```

3. **HTTP 相关**：添加到 `http.go`
   ```go
   HeaderNewHeader = "X-New-Header"
   ```
