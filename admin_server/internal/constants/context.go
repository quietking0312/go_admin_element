package constants

// ContextKey 是 context 键的类型，使用自定义类型避免冲突
type ContextKey string

// Context 相关常量
const (
	// ContextKeyRequestID 请求ID在 context 中的键名
	ContextKeyRequestID ContextKey = "request_id"
	// ContextKeyGinContext gin.Context 在标准 context 中的键名
	ContextKeyGinContext ContextKey = "gin_context"
	// ContextKeyRequestParams 请求参数在 context 中的键名
	ContextKeyRequestParams ContextKey = "request_params"
	// ContextKeyUserID 用户ID在 context 中的键名
	ContextKeyUserID ContextKey = "user_id"
	// ContextKeyUsername 用户名在 context 中的键名
	ContextKeyUsername ContextKey = "username"
	// ContextKeyRoleID 角色ID在 context 中的键名
	ContextKeyRoleID ContextKey = "role_id"
	// ContextKeyRoles 角色列表在 context 中的键名
	ContextKeyRoles ContextKey = "roles"
	// ContextKeyPermissions 权限列表在 context 中的键名
	ContextKeyPermissions ContextKey = "permissions"
	// ContextKeyClaims JWT Claims 在 context 中的键名
	ContextKeyClaims ContextKey = "claims"
)

// String 返回字符串形式
func (k ContextKey) String() string {
	return string(k)
}
