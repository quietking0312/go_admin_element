// Package define 提供后端所有常量的统一管理
//
// 包含以下常量类别：
// - Context: Context 相关的键名常量
// - Permissions: 权限标识常量
// - HTTP: HTTP Header、Content-Type 等常量
//
// 使用示例：
//
//	import "admin_server/internal/define"
//
//	// 使用 Context Key
//	requestID := c.Get(define.ContextKeyRequestID.String())
//
//	// 使用权限常量
//	hasPerm := define.IsProtectedPermission(define.PermLogDelete)
//
//	// 使用 HTTP Header
//	requestID := c.GetHeader(define.HeaderRequestID)
package define
