package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"time"

	"admin_server/component/mlog"
	"admin_server/internal/utils"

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

		// 2.1 将 request_id 注入到标准 context
		c.Request = c.Request.WithContext(utils.WithRequestID(c.Request.Context(), requestID))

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

		// 获取请求参数并记录
		if params := utils.GetRequestParams(c.Request.Context()); params != nil {
			paramsJSON := marshalParams(params)
			if paramsJSON != "" {
				fields = append(fields, zap.String("params", paramsJSON))
			}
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

// sensitiveFields 敏感字段名列表（会被自动脱敏）
var sensitiveFields = []string{
	"password", "passwd", "pwd",
	"secret", "token", "auth",
	"credit_card", "card_no", "cvv",
	"phone", "email", "id_card",
}

// isSensitiveField 检查字段是否是敏感字段
func isSensitiveField(name string) bool {
	lower := strings.ToLower(name)
	for _, field := range sensitiveFields {
		if strings.Contains(lower, field) {
			return true
		}
	}
	return false
}

// marshalParams 将参数结构体序列化为 JSON，自动脱敏敏感字段
func marshalParams(v interface{}) string {
	if v == nil {
		return ""
	}

	// 如果是字符串，直接返回（已序列化）
	if s, ok := v.(string); ok {
		return s
	}

	// 尝试序列化为 JSON
	data, err := json.Marshal(v)
	if err != nil {
		// 如果序列化失败，尝试使用反射处理
		return marshalWithReflection(v)
	}

	// 解析回 map 进行脱敏处理
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return string(data)
	}

	// 脱敏敏感字段
	sanitizeMap(m)

	// 重新序列化
	result, _ := json.Marshal(m)
	return string(result)
}

// sanitizeMap 对 map 中的敏感字段进行脱敏
func sanitizeMap(m map[string]interface{}) {
	for k, v := range m {
		if isSensitiveField(k) {
			m[k] = "***"
		} else if vm, ok := v.(map[string]interface{}); ok {
			sanitizeMap(vm)
		}
	}
}

// marshalWithReflection 使用反射序列化结构体（备用方案）
func marshalWithReflection(v interface{}) string {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return ""
	}

	typ := val.Type()
	result := make(map[string]interface{})

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// 跳过未导出的字段
		if !field.CanInterface() {
			continue
		}

		// 获取字段名（优先使用 json tag）
		name := fieldType.Name
		if tag := fieldType.Tag.Get("json"); tag != "" {
			name = strings.Split(tag, ",")[0]
		}

		// 敏感字段脱敏
		if isSensitiveField(name) {
			result[name] = "***"
		} else {
			result[name] = field.Interface()
		}
	}

	data, _ := json.Marshal(result)
	return string(data)
}
