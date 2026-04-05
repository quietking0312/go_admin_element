package utils

import (
	"context"

	"github.com/gin-gonic/gin"
)

// contextKey 是 context 键的类型，使用自定义类型避免冲突
type contextKey string

const (
	// RequestIDContextKey 是 request_id 在 context 中的键名
	RequestIDContextKey contextKey = "request_id"
	// GinContextKey 是 gin.Context 在标准 context 中的键名
	GinContextKey contextKey = "gin_context"
	// RequestParamsContextKey 是请求参数在 context 中的键名
	RequestParamsContextKey contextKey = "request_params"
)

// WithRequestID 将 request_id 添加到 context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDContextKey, requestID)
}

// GetRequestID 从 context 中获取 request_id
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(RequestIDContextKey); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// WithGinContext 将 gin.Context 添加到标准 context
func WithGinContext(ctx context.Context, c *gin.Context) context.Context {
	return context.WithValue(ctx, GinContextKey, c)
}

// GetGinContext 从标准 context 中获取 gin.Context
func GetGinContext(ctx context.Context) *gin.Context {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(GinContextKey); v != nil {
		if c, ok := v.(*gin.Context); ok {
			return c
		}
	}
	return nil
}

// NewContextFromGin 从 gin.Context 创建标准 context，包含 request_id
func NewContextFromGin(c *gin.Context) context.Context {
	if c == nil {
		return context.Background()
	}

	// 从 gin context 获取 request_id
	var requestID string
	if v, exists := c.Get("request_id"); exists {
		if id, ok := v.(string); ok {
			requestID = id
		}
	}

	// 创建标准 context 并注入 request_id
	ctx := context.Background()
	if requestID != "" {
		ctx = WithRequestID(ctx, requestID)
	}

	// 将 gin context 也存入，以备不时之需
	ctx = WithGinContext(ctx, c)

	return ctx
}

// WithRequestParams 将请求参数存入 context
func WithRequestParams(ctx context.Context, params interface{}) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, RequestParamsContextKey, params)
}

// GetRequestParams 从 context 获取请求参数
func GetRequestParams(ctx context.Context) interface{} {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(RequestParamsContextKey); v != nil {
		return v
	}
	return nil
}
