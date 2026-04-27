package middleware

import (
	"admin_server/internal/define"
	"admin_server/internal/handler/pb"
	"fmt"
	"github.com/quietking0312/component/mlog"
	"net/http"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RecoveryConfig recovery 中间件配置
type RecoveryConfig struct {
	// 是否打印堆栈信息
	PrintStack bool
	// 堆栈大小限制
	StackSize int
	// 跳过的帧数（用于定位真正的panic位置）
	SkipFrames int
}

// DefaultRecoveryConfig 默认配置
var DefaultRecoveryConfig = RecoveryConfig{
	PrintStack: true,
	StackSize:  4096,
	SkipFrames: 3,
}

// Recovery 自定义 panic 恢复中间件
// 捕获并处理请求过程中的 panic，防止服务器崩溃
func Recovery() gin.HandlerFunc {
	return RecoveryWithConfig(DefaultRecoveryConfig)
}

// RecoveryWithConfig 使用自定义配置的 recovery 中间件
func RecoveryWithConfig(config RecoveryConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			// 无论是否 panic，都归还 Session 到对象池
			if s, ok := define.SessionFromGin(c); ok {
				define.ReleaseSession(s)
			}

			if err := recover(); err != nil {
				// 获取请求信息
				requestID := GetRequestID(c)
				path := c.Request.URL.Path
				method := c.Request.Method
				clientIP := c.ClientIP()

				// 记录 panic 错误日志
				fields := []zap.Field{
					zap.String("request_id", requestID),
					zap.String("method", method),
					zap.String("path", path),
					zap.String("client_ip", clientIP),
					zap.Any("error", err),
				}

				// 获取堆栈信息
				if config.PrintStack {
					stack := getStack(config.StackSize, config.SkipFrames)
					fields = append(fields, zap.String("stack", stack))
				}

				mlog.With(zap.String("request_id", requestID)).Error("panic recovered", fields...)

				// 返回错误响应
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":       pb.ResponseCode_CODE_INTERNAL_ERROR,
					"message":    "服务器内部错误",
					"request_id": requestID,
				})
			}
		}()

		c.Next()
	}
}

// getStack 获取堆栈信息
func getStack(size int, skip int) string {
	buf := make([]byte, size)
	n := runtime.Stack(buf, false)

	// 转换为字符串
	stack := string(buf[:n])

	// 按行分割
	lines := strings.Split(stack, "\n")

	// 跳过前几个帧（通常是 runtime 和当前函数的帧）
	if len(lines) > skip*2 {
		lines = lines[skip*2:]
	}

	// 限制堆栈行数，避免返回过多内容
	maxLines := 50
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}

	return strings.Join(lines, "\n")
}

// RecoveryWithLogger 使用自定义 logger 的 recovery 中间件
// 适用于需要特殊日志处理的场景
func RecoveryWithLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			// 无论是否 panic，都归还 Session 到对象池
			if s, ok := define.SessionFromGin(c); ok {
				define.ReleaseSession(s)
			}

			if err := recover(); err != nil {
				requestID := GetRequestID(c)
				path := c.Request.URL.Path
				method := c.Request.Method

				// 获取堆栈
				buf := make([]byte, 4096)
				n := runtime.Stack(buf, false)
				stack := string(buf[:n])

				// 使用提供的 logger 记录
				logger.Error("panic recovered",
					zap.String("request_id", requestID),
					zap.String("method", method),
					zap.String("path", path),
					zap.Any("error", err),
					zap.String("stack", stack),
				)

				// 返回错误响应
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":       pb.ResponseCode_CODE_INTERNAL_ERROR,
					"message":    "服务器内部错误",
					"request_id": requestID,
				})
			}
		}()

		c.Next()
	}
}

// SafeHandler 包装 handler，捕获 panic 并返回错误
// 用于处理非 gin 上下文的 panic 恢复
func SafeHandler(handler func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			// 获取堆栈
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			stack := string(buf[:n])

			err = fmt.Errorf("panic: %v\nstack: %s", r, stack)
		}
	}()

	return handler()
}

// SafeGo 安全地启动 goroutine，自动捕获 panic
// 适用于需要在 goroutine 中进行 panic 恢复的场景
func SafeGo(fn func()) {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				// 获取堆栈
				buf := make([]byte, 4096)
				n := runtime.Stack(buf, false)
				stack := string(buf[:n])

				mlog.Error("goroutine panic recovered",
					zap.Any("error", err),
					zap.String("stack", stack),
				)
			}
		}()

		fn()
	}()
}
