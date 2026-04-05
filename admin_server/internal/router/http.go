package router

import (
	"admin_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// NewGinEngine 创建并返回一个新的 Gin Engine 实例
func NewGinEngine() *gin.Engine {
	// 创建默认的 Gin 引擎（包含 Logger 和 Recovery 中间件）
	router := gin.Default()
	return router
}

// NewGinEngineWithMode 根据指定模式创建 Gin Engine
// mode: debug, release, test
func NewGinEngineWithMode(mode string) *gin.Engine {
	gin.SetMode(mode)
	router := gin.New()
	return router
}

// NewGinEngineWithMiddleware 创建带有自定义中间件的 Gin Engine
func NewGinEngineWithMiddleware(middleware ...gin.HandlerFunc) *gin.Engine {
	router := gin.New()

	// 添加 Recovery 中间件（防止 panic）
	router.Use(gin.Recovery())

	// 添加自定义中间件
	if len(middleware) > 0 {
		router.Use(middleware...)
	}

	return router
}

// SetupRouter 配置并返回完整的路由
func SetupRouter() *gin.Engine {
	r := NewGinEngine()

	// 注册全局中间件
	registerMiddleware(r)

	// 注册基础路由
	registerBaseRoutes(r)

	// 注册 v1 版本 API 路由
	RegisterV1Routes(r)

	return r
}

// registerMiddleware 注册全局中间件
func registerMiddleware(r *gin.Engine) {
	// 请求ID中间件（需要放在最前面，确保后续中间件都能使用 request_id）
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
