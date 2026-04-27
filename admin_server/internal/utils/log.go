package utils

import (
	"context"

	"github.com/quietking0312/component/mlog"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ==================== 带 request_id 的日志函数 ====================

// LogWithContext 从 context 获取 request_id 并返回带 request_id 的 logger
func LogWithContext(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return mlog.Logger()
	}

	// 尝试从 context 获取 request_id
	requestID := GetRequestID(ctx)
	if requestID != "" {
		return mlog.Logger().With(zap.String("request_id", requestID))
	}

	// 尝试获取 gin context
	if c := GetGinContext(ctx); c != nil {
		return LogWithGin(c)
	}
	return mlog.Logger()
}

// LogWithGin 从 gin.Context 获取 request_id 并返回带 request_id 的 logger
func LogWithGin(c *gin.Context) *zap.Logger {
	if c == nil {
		return mlog.Logger()
	}
	if v, exists := c.Get("request_id"); exists {
		if id, ok := v.(string); ok && id != "" {
			return mlog.Logger().With(zap.String("request_id", id))
		}
	}
	return mlog.Logger()
}

// ==================== Debug 日志 ====================

// DebugContext 使用 context 记录 Debug 日志
func DebugContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Debug(msg, fields...)
}

// DebugContextf 使用 context 记录 Debug 日志（格式化）
func DebugContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Debugf(template, args...)
}

// DebugGin 使用 gin.Context 记录 Debug 日志
func DebugGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Debug(msg, fields...)
}

// ==================== Info 日志 ====================

// InfoContext 使用 context 记录 Info 日志
func InfoContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Info(msg, fields...)
}

// InfoContextf 使用 context 记录 Info 日志（格式化）
func InfoContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Infof(template, args...)
}

// InfoGin 使用 gin.Context 记录 Info 日志
func InfoGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Info(msg, fields...)
}

// ==================== Warn 日志 ====================

// WarnContext 使用 context 记录 Warn 日志
func WarnContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Warn(msg, fields...)
}

// WarnContextf 使用 context 记录 Warn 日志（格式化）
func WarnContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Warnf(template, args...)
}

// WarnGin 使用 gin.Context 记录 Warn 日志
func WarnGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Warn(msg, fields...)
}

// ==================== Error 日志 ====================

// ErrorContext 使用 context 记录 Error 日志
func ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Error(msg, fields...)
}

// ErrorContextf 使用 context 记录 Error 日志（格式化）
func ErrorContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Errorf(template, args...)
}

// ErrorGin 使用 gin.Context 记录 Error 日志
func ErrorGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Error(msg, fields...)
}

// ==================== Fatal 日志 ====================

// FatalContext 使用 context 记录 Fatal 日志
func FatalContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Fatal(msg, fields...)
}

// FatalContextf 使用 context 记录 Fatal 日志（格式化）
func FatalContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Fatalf(template, args...)
}

// FatalGin 使用 gin.Context 记录 Fatal 日志
func FatalGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Fatal(msg, fields...)
}

// ==================== Panic 日志 ====================

// PanicContext 使用 context 记录 Panic 日志
func PanicContext(ctx context.Context, msg string, fields ...zap.Field) {
	LogWithContext(ctx).Panic(msg, fields...)
}

// PanicContextf 使用 context 记录 Panic 日志（格式化）
func PanicContextf(ctx context.Context, template string, args ...interface{}) {
	LogWithContext(ctx).Sugar().Panicf(template, args...)
}

// PanicGin 使用 gin.Context 记录 Panic 日志
func PanicGin(c *gin.Context, msg string, fields ...zap.Field) {
	LogWithGin(c).Panic(msg, fields...)
}
