package router

import (
	"net/http"
	"net/http/pprof"
	"strings"

	"admin_server/internal/constants"

	"github.com/gin-gonic/gin"
)

// RegisterPprofRoutes 注册 pprof 性能分析路由
// 注意：pprof 路由包含敏感信息，建议仅在开发环境或受保护的环境中启用
func RegisterPprofRoutes(r *gin.Engine) {
	// 创建 pprof 路由组，添加基础访问控制
	pprofGroup := r.Group("/debug/pprof")
	{
		// 基础访问控制中间件
		pprofGroup.Use(pprofAccessControl())

		// pprof 主页
		pprofGroup.GET("/", gin.WrapF(pprof.Index))

		// 堆内存分析
		pprofGroup.GET("/heap", gin.WrapF(pprof.Handler("heap").ServeHTTP))

		// CPU 分析（需要手动启动/停止）
		pprofGroup.GET("/profile", gin.WrapF(pprof.Profile))

		// 程序执行追踪
		pprofGroup.GET("/trace", gin.WrapF(pprof.Trace))

		// Goroutine 分析
		pprofGroup.GET("/goroutine", gin.WrapF(pprof.Handler("goroutine").ServeHTTP))

		// 线程创建分析
		pprofGroup.GET("/threadcreate", gin.WrapF(pprof.Handler("threadcreate").ServeHTTP))

		// 阻塞分析
		pprofGroup.GET("/block", gin.WrapF(pprof.Handler("block").ServeHTTP))

		// Mutex 分析
		pprofGroup.GET("/mutex", gin.WrapF(pprof.Handler("mutex").ServeHTTP))

		// 所有分析数据
		pprofGroup.GET("/allocs", gin.WrapF(pprof.Handler("allocs").ServeHTTP))

		// 符号表（用于解析地址）
		pprofGroup.GET("/symbol", gin.WrapF(pprof.Symbol))

		// 获取单个符号（用于解析地址）
		pprofGroup.POST("/symbol", gin.WrapF(pprof.Symbol))

		// cmdline 参数
		pprofGroup.GET("/cmdline", gin.WrapF(pprof.Cmdline))
	}
}

// pprofAccessControl pprof 访问控制中间件
// 只允许本地访问或具有特定 Header 的请求
func pprofAccessControl() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取客户端 IP
		clientIP := c.ClientIP()

		// 允许本地访问
		if isLocalIP(clientIP) {
			c.Next()
			return
		}

		// 或者检查特殊的访问密钥（通过 Header）
		// 可以通过环境变量设置密钥
		accessKey := c.GetHeader(constants.HeaderPprofKey)
		if accessKey != "" && accessKey == getPprofAccessKey() {
			c.Next()
			return
		}

		// 拒绝访问
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"code":    403,
			"message": "pprof access denied: only local access or valid key allowed",
		})
	}
}

// isLocalIP 检查是否是本地 IP
func isLocalIP(ip string) bool {
	// 处理 IPv6 本地地址
	if ip == "::1" || ip == "[::1]" {
		return true
	}
	// 处理 IPv4 本地地址
	if ip == "127.0.0.1" {
		return true
	}
	// 处理 IPv4 本地网络
	if strings.HasPrefix(ip, "127.") {
		return true
	}
	// 处理私有网络（可选，根据需要启用）
	// if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") {
	// 	return true
	// }
	return false
}

// getPprofAccessKey 获取 pprof 访问密钥
// 实际项目中应该从环境变量或配置文件读取
func getPprofAccessKey() string {
	// 可以通过环境变量设置：PROFPPROF_ACCESS_KEY
	// return os.Getenv("PPROF_ACCESS_KEY")
	return ""
}

// PprofEnabled 检查是否启用 pprof
// 根据环境变量或配置决定是否启用
func PprofEnabled() bool {
	// 可以通过环境变量控制：ENABLE_PPROF=true
	// return os.Getenv("ENABLE_PPROF") == "true"
	// 默认在 debug 模式下启用
	return gin.Mode() == gin.DebugMode
}
