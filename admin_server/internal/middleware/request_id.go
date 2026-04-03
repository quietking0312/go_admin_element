package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"admin_server/component/mlog"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	// RequestIDHeader 请求ID在HTTP Header中的名称
	RequestIDHeader = "X-Request-ID"
	// RequestIDContextKey 请求ID在Gin Context中的键名
	RequestIDContextKey = "request_id"
)

// RequestID 为每个请求生成/提取唯一请求ID的中间件
// 如果请求头中已包含 X-Request-ID，则直接使用；否则生成一个新的唯一ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 1. 获取或生成请求ID
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = generateRequestID()
		}

		// 2. 将请求ID设置到响应头和Context中
		c.Writer.Header().Set(RequestIDHeader, requestID)
		c.Set(RequestIDContextKey, requestID)

		// 3. 记录请求开始日志
		mlog.CtxInfo(c, "request started",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)

		// 4. 继续处理请求
		c.Next()

		// 5. 记录请求结束日志
		duration := time.Since(start)
		if raw != "" {
			path = path + "?" + raw
		}

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", duration),
			zap.String("client_ip", c.ClientIP()),
		}

		// 如果有错误，记录错误信息
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("error", c.Errors.String()))
			mlog.CtxError(c, "request completed with errors", fields...)
		} else {
			mlog.CtxInfo(c, "request completed", fields...)
		}
	}
}

// generateRequestID 生成一个16字节的随机唯一ID（32位十六进制字符串）
func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// 如果随机读取失败，回退到时间戳+计数器的方式
		return time.Now().Format("20060102150405") + "00000000000000"
	}
	return hex.EncodeToString(b)
}

// GetRequestID 从Gin Context中获取请求ID
func GetRequestID(c *gin.Context) string {
	if v, exists := c.Get(RequestIDContextKey); exists {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
