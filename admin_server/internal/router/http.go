package router

import (
	"admin_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置并返回完整的路由
func SetupRouter() *gin.Engine {
	r := gin.New()
	// 注册全局中间件
	registerMiddleware(r)

	// 注册基础路由
	registerBaseRoutes(r)

	// 注册 pprof 性能分析路由（仅在 debug 模式下启用）
	if PprofEnabled() {
		RegisterPprofRoutes(r)
	}

	// 注册 v1 版本 API 路由
	RegisterV1Routes(r)

	return r
}

// registerMiddleware 注册全局中间件
func registerMiddleware(r *gin.Engine) {
	// Recovery 中间件（必须放在最前面，捕获所有 panic）
	r.Use(middleware.Recovery())
	// 请求ID中间件（需要放在 Recovery 之后，确保后续中间件都能使用 request_id）
	r.Use(middleware.RequestID())
	// 跨域中间件
	r.Use(middleware.CORS())
	// 操作日志中间件（放在 CORS 之后，JWT 之前，以便记录所有请求）
	r.Use(middleware.OperationLogMiddleware())
}

// registerBaseRoutes 注册基础路由
func registerBaseRoutes(r *gin.Engine) {
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    0,
			"message": "ok",
			"data":    gin.H{"status": "healthy"},
		})
	})
}
