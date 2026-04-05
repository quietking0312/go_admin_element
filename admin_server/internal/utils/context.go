package utils

import (
	"context"

	"admin_server/internal/constants"

	"github.com/gin-gonic/gin"
)

// WithRequestID 将 request_id 添加到 context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, constants.ContextKeyRequestID, requestID)
}

// GetRequestID 从 context 中获取 request_id
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(constants.ContextKeyRequestID); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// WithGinContext 将 gin.Context 添加到标准 context
func WithGinContext(ctx context.Context, c *gin.Context) context.Context {
	return context.WithValue(ctx, constants.ContextKeyGinContext, c)
}

// GetGinContext 从标准 context 中获取 gin.Context
func GetGinContext(ctx context.Context) *gin.Context {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(constants.ContextKeyGinContext); v != nil {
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
	if v, exists := c.Get(constants.ContextKeyRequestID.String()); exists {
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
	return context.WithValue(ctx, constants.ContextKeyRequestParams, params)
}

// GetRequestParams 从 context 获取请求参数
func GetRequestParams(ctx context.Context) interface{} {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(constants.ContextKeyRequestParams); v != nil {
		return v
	}
	return nil
}
