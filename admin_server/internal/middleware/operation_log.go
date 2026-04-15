package middleware

import (
	"admin_server/internal/define"
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// OperationLogMiddleware 操作日志中间件
// 自动记录 HTTP 请求的操作日志
func OperationLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		startTime := time.Now()

		// 读取请求体
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			// 重置请求体，以便后续处理可以读取
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 创建响应记录器
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		// 处理请求
		c.Next()

		// 计算执行时间
		executeTime := time.Since(startTime).Milliseconds()

		// 异步记录日志
		go func() {
			recordOperationLog(c, requestBody, blw.body.String(), int(executeTime))
		}()
	}
}

// bodyLogWriter 用于捕获响应体的写入器
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// recordOperationLog 记录操作日志
func recordOperationLog(c *gin.Context, requestBody []byte, responseBody string, executeTime int) {
	// 跳过不需要记录的请求
	if shouldSkip(c.Request.URL.Path, c.Request.Method) {
		return
	}

	// 获取用户信息
	userId := uint64(0)
	username := "匿名用户"

	if uid, exists := c.Get(define.ContextKeyUserID); exists {
		if id, ok := uid.(uint64); ok {
			userId = id
		}
	}
	if uname, exists := c.Get(define.ContextKeyUsername); exists {
		if name, ok := uname.(string); ok && name != "" {
			username = name
		}
	}

	// 解析模块和操作
	module, action := parseModuleAndAction(c.Request.URL.Path, c.Request.Method)

	// 获取请求参数（脱敏处理 + 清理特殊字符）
	requestParams := sanitizeString(maskSensitiveData(string(requestBody)))

	// 限制响应数据长度 + 清理特殊字符
	responseData := sanitizeString(truncateString(responseBody, 2000))

	// 判断状态（根据 HTTP 状态码和业务码）
	status := int8(1) // 默认成功
	if c.Writer.Status() >= 400 {
		status = 0 // 失败
	}

	// 获取错误信息
	errorMsg := ""
	if status == 0 && responseBody != "" {
		// 尝试从响应中解析错误信息
		var resp map[string]interface{}
		if err := json.Unmarshal([]byte(responseBody), &resp); err == nil {
			if msg, ok := resp["message"].(string); ok {
				errorMsg = msg
			}
		}
	}

	// 创建日志服务
	logService := service.NewOperationLogService()

	// 创建日志记录
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := logService.Create(ctx, &service.CreateOperationLogRequest{
		UserId:        userId,
		Username:      username,
		Module:        module,
		Action:        action,
		Description:   generateDescription(module, action),
		RequestMethod: c.Request.Method,
		RequestUrl:    c.Request.URL.Path,
		RequestParams: requestParams,
		ResponseData:  responseData,
		Ip:            c.ClientIP(),
		IpLocation:    "", // 可通过 IP 库解析
		UserAgent:     c.Request.UserAgent(),
		ExecuteTime:   int(executeTime),
		Status:        status,
		ErrorMsg:      errorMsg,
	})

	if err != nil {
		// 尝试记录简化版日志（不包含可能出问题的 response_data）
		_, err2 := logService.Create(ctx, &service.CreateOperationLogRequest{
			UserId:        userId,
			Username:      username,
			Module:        module,
			Action:        action,
			Description:   generateDescription(module, action),
			RequestMethod: c.Request.Method,
			RequestUrl:    c.Request.URL.Path,
			RequestParams: "",
			ResponseData:  "",
			Ip:            c.ClientIP(),
			IpLocation:    "",
			UserAgent:     "",
			ExecuteTime:   int(executeTime),
			Status:        status,
			ErrorMsg:      "日志记录失败: " + truncateString(err.Error(), 200),
		})
		if err2 != nil {
			utils.ErrorContext(c.Request.Context(), "record operation log failed",
				zap.Error(err),
				zap.Error(err2))
		} else {
			utils.WarnContext(c.Request.Context(), "record operation log with fallback",
				zap.Error(err))
		}
	}
}

// shouldSkip 判断是否需要跳过记录
func shouldSkip(path, method string) bool {
	// 跳过登录接口（密码敏感）
	if strings.Contains(path, "/auth/login") {
		return true
	}
	// 跳过日志查询接口（避免循环记录）
	if strings.Contains(path, "/logs") {
		return true
	}
	// 跳过 GET 请求（可选，根据需求决定是否记录查询操作）
	// if method == "GET" {
	// 	return true
	// }
	// 跳过静态资源
	if strings.HasPrefix(path, "/static/") ||
		strings.HasPrefix(path, "/uploads/") ||
		strings.Contains(path, ".") {
		return true
	}
	return false
}

// parseModuleAndAction 解析模块和操作
func parseModuleAndAction(path, method string) (module, action string) {
	// 移除 /api/v1 前缀
	path = regexp.MustCompile(`^/api/v\d+`).ReplaceAllString(path, "")
	path = strings.TrimPrefix(path, "/")

	// 分割路径
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return "other", "unknown"
	}

	// 第一个部分作为模块
	module = parts[0]

	// 根据 HTTP 方法和路径判断操作
	switch method {
	case "GET":
		if len(parts) > 1 && isNumeric(parts[len(parts)-1]) {
			action = "detail"
		} else if strings.Contains(path, "/list") || strings.Contains(path, "/all") {
			action = "list"
		} else {
			action = "query"
		}
	case "POST":
		if strings.Contains(path, "/create") {
			action = "create"
		} else {
			action = "create"
		}
	case "PUT":
		action = "update"
	case "DELETE":
		if strings.Contains(path, "/clear") {
			action = "clear"
		} else if strings.Contains(path, "/batch") {
			action = "batch_delete"
		} else {
			action = "delete"
		}
	case "PATCH":
		action = "modify"
	default:
		action = strings.ToLower(method)
	}

	return module, action
}

// isNumeric 判断字符串是否为数字
func isNumeric(s string) bool {
	return regexp.MustCompile(`^\d+$`).MatchString(s)
}

// generateDescription 生成操作描述
func generateDescription(module, action string) string {
	moduleNames := map[string]string{
		"user":    "用户",
		"role":    "角色",
		"menu":    "菜单",
		"log":     "日志",
		"auth":    "认证",
		"system":  "系统",
		"setting": "设置",
		"demo":    "演示",
		"other":   "其他",
	}

	actionNames := map[string]string{
		"create":       "创建",
		"update":       "更新",
		"delete":       "删除",
		"batch_delete": "批量删除",
		"clear":        "清空",
		"list":         "查询列表",
		"detail":       "查看详情",
		"query":        "查询",
		"modify":       "修改",
	}

	moduleName := moduleNames[module]
	if moduleName == "" {
		moduleName = module
	}

	actionName := actionNames[action]
	if actionName == "" {
		actionName = action
	}

	return actionName + moduleName
}

// maskSensitiveData 脱敏敏感数据
func maskSensitiveData(data string) string {
	if data == "" {
		return ""
	}

	// 尝试解析 JSON
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(data), &jsonData); err != nil {
		// 不是 JSON，直接返回前 500 字符
		return truncateString(data, 500)
	}

	// 敏感字段脱敏
	sensitiveFields := []string{"password", "old_password", "new_password", "token", "secret", "key"}
	for _, field := range sensitiveFields {
		if _, exists := jsonData[field]; exists {
			jsonData[field] = "******"
		}
	}

	// 转换回字符串
	maskedData, _ := json.Marshal(jsonData)
	return string(maskedData)
}

// truncateString 截断字符串（按字符数，避免截断 UTF-8 字符）
func truncateString(s string, maxLen int) string {
	// 将字符串转换为 rune 切片以正确处理 UTF-8 字符
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "... [truncated]"
}

// sanitizeString 清理字符串，移除可能导致 MySQL 编码错误的字符
func sanitizeString(s string) string {
	// 替换可能的问题字符
	// 1. 替换 null 字符
	// 2. 替换 MySQL 不支持的 UTF-8 字符（如某些 Emoji 的变体）
	var result []rune
	for _, r := range s {
		// 跳过 null 字符和控制字符（除了常见的换行、制表符）
		if r == 0 {
			continue
		}
		// 跳过 MySQL utf8mb4 不支持的字符（超出 U+10FFFF 的字符）
		if r > 0x10FFFF {
			continue
		}
		// 跳过替代字符区域（surrogates）U+D800-U+DFFF
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		result = append(result, r)
	}
	return string(result)
}
