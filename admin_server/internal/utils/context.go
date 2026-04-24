package utils

import (
	"context"
	"net/http"

	"admin_server/internal/define"

	"github.com/gin-gonic/gin"
)

// WithRequestID 将 request_id 添加到 context（基于 Session）
func WithRequestID(ctx context.Context, requestID string) context.Context {
	s := define.MustSessionFromContext(ctx)
	s.RequestID = requestID
	return define.NewSessionContext(ctx, s)
}

// GetRequestID 从 context 中获取 request_id（优先从 Session 读取，回退到标准 context key）
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	// 优先从 Session 读取
	if id := define.MustSessionFromContext(ctx).RequestID; id != "" {
		return id
	}
	// 回退到标准 context key（兼容 component 层写入的 request_id）
	if v := ctx.Value("request_id"); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// WithGinContext 将 gin.Context 添加到标准 context
func WithGinContext(ctx context.Context, c *gin.Context) context.Context {
	return context.WithValue(ctx, define.ContextKeyGinContext, c)
}

// GetGinContext 从标准 context 中获取 gin.Context
func GetGinContext(ctx context.Context) *gin.Context {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(define.ContextKeyGinContext); v != nil {
		if c, ok := v.(*gin.Context); ok {
			return c
		}
	}
	return nil
}

// NewContextFromGin 从 gin.Context 创建标准 context，包含 Session
func NewContextFromGin(c *gin.Context) context.Context {
	if c == nil {
		return context.Background()
	}

	s := define.MustSessionFromGin(c)
	ctx := context.Background()
	ctx = define.NewSessionContext(ctx, s)
	ctx = WithGinContext(ctx, c)

	return ctx
}

// WithRequestParams 将请求参数存入 context（基于 Session）
func WithRequestParams(ctx context.Context, params interface{}) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	s := define.MustSessionFromContext(ctx)
	s.Params = params
	return define.NewSessionContext(ctx, s)
}

// GetRequestParams 从 context 获取请求参数（基于 Session）
func GetRequestParams(ctx context.Context) interface{} {
	if ctx == nil {
		return nil
	}
	return define.MustSessionFromContext(ctx).Params
}

// SetSession 将 Session 同时挂载到 gin.Context 和标准 context，
// 并同步到 gin.Context 的 Key-Value 存储以保持向后兼容。
func SetSession(c *gin.Context, s *define.Session) {
	if c == nil || s == nil {
		return
	}
	if c.Request == nil {
		c.Request = &http.Request{}
	}
	c.Request = c.Request.WithContext(define.NewSessionContext(c.Request.Context(), s))
	// 同步到 gin.Context，保持向后兼容
	c.Set(define.ContextKeyRequestID, s.RequestID)
	c.Set(define.ContextKeyUserID, s.UserID)
	c.Set(define.ContextKeyUsername, s.Username)
	c.Set(define.ContextKeyRoleID, s.RoleID)
	c.Set(define.ContextKeyRoles, s.Roles)
	c.Set(define.ContextKeyPermissions, s.Permissions)
	c.Set(define.ContextKeyClaims, s.Claims)
	if s.Params != nil {
		c.Set(define.ContextKeyRequestParams, s.Params)
	}
}

// GetSession 从 gin.Context 获取 Session 快捷方法
func GetSession(c *gin.Context) *define.Session {
	return define.MustSessionFromGin(c)
}
