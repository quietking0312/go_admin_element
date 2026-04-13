package router

import (
	"admin_server/internal/constants"
	"admin_server/internal/handler"
	"admin_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterV1Routes 注册 v1 版本 API 路由
func RegisterV1Routes(r *gin.Engine) {
	// 创建 handler 实例
	userHandler := handler.NewUserHandler()
	roleHandler := handler.NewRoleHandler()
	menuHandler := handler.NewMenuHandler()
	authHandler := handler.NewAuthHandler()
	demoHandler := handler.NewDemoHandler()
	logHandler := handler.NewOperationLogHandler()

	// API 路由组
	api := r.Group("/api")
	{
		// v1 版本
		v1 := api.Group("/v1")
		{
			// 认证相关 - 公开接口（不需要登录）
			auth := v1.Group("/auth")
			{
				auth.POST("/login", userHandler.Login)
			}

			// 认证相关 - 需要登录的接口
			authRequired := v1.Group("/auth")
			authRequired.Use(middleware.JWTAuth())
			{
				authRequired.GET("/info", authHandler.GetUserInfo)
				authRequired.GET("/menus", authHandler.GetUserMenus)
			}

			// 需要登录的路由
			authorized := v1.Group("")
			authorized.Use(middleware.JWTAuth())
			{
				// 用户相关
				registerUserRoutes(authorized, userHandler)

				// 角色相关
				registerRoleRoutes(authorized, roleHandler)

				// 菜单相关
				registerMenuRoutes(authorized, menuHandler)

				// Demo 路由
				registerDemoRoutes(authorized, demoHandler)

				// 操作日志路由
				registerOperationLogRoutes(authorized, logHandler)
			}
		}
	}
}

// registerUserRoutes 注册用户路由
func registerUserRoutes(r *gin.RouterGroup, h *handler.UserHandler) {
	user := r.Group("/user")
	{
		user.GET("/list", h.List)
		user.POST("/create", h.Create)
		user.GET("/profile", h.GetProfile)
		user.PUT("/password", h.UpdatePassword)
		user.GET("/:id", h.GetByID)
		user.PUT("/:id", h.Update)
		user.DELETE("/:id", h.Delete)
	}
}

// registerRoleRoutes 注册角色路由
func registerRoleRoutes(r *gin.RouterGroup, h *handler.RoleHandler) {
	role := r.Group("/role")
	{
		role.GET("/list", h.List)
		role.GET("/all", h.GetAll)
		role.POST("/create", h.Create)
		role.GET("/:id", h.GetByID)
		role.PUT("/:id", h.Update)
		role.DELETE("/:id", h.Delete)
		role.GET("/:id/menus", h.GetMenus)
		role.PUT("/:id/menus", h.AssignMenus)
		role.GET("/:id/permissions", h.GetPermissions)
	}
}

// registerMenuRoutes 注册菜单路由
func registerMenuRoutes(r *gin.RouterGroup, h *handler.MenuHandler) {
	menu := r.Group("/menu")
	{
		menu.GET("/list", h.List)
		menu.GET("/tree", h.GetTree)
		menu.GET("/types", h.GetMenuTypes)
		menu.POST("/create", h.Create)
		menu.GET("/:id", h.GetByID)
		menu.PUT("/:id", h.Update)
		menu.DELETE("/:id", h.Delete)
	}

	// 用户菜单和权限（用于前端动态路由和按钮权限）
	user := r.Group("/user")
	{
		user.GET("/menus", h.GetUserMenus)
		user.GET("/permissions", h.GetUserPermissions)
		user.POST("/check-permission", h.CheckPermission)
	}
}

// registerDemoRoutes 注册 Demo 路由
func registerDemoRoutes(r *gin.RouterGroup, h *handler.DemoHandler) {
	demo := r.Group("/demo")
	{
		demo.GET("/list", h.List)
		demo.GET("/export", h.ExportExcel)
		demo.POST("/upload", h.Upload)
		demo.GET("/files", h.GetFiles)
		demo.PUT("/:id", h.Update)
		demo.DELETE("/:id", h.Delete)
	}
}

// registerOperationLogRoutes 注册操作日志路由
func registerOperationLogRoutes(r *gin.RouterGroup, h *handler.OperationLogHandler) {
	log := r.Group("/logs")
	{
		log.GET("/list", h.List)
		log.GET("/options", h.GetFilterOptions)
		log.GET("/:id", h.GetByID)
		log.DELETE("/:id", middleware.RequirePermission(constants.PermLogDelete), h.Delete)
		log.DELETE("/batch", middleware.RequirePermission(constants.PermLogDelete), h.DeleteBatch)
		log.DELETE("/clear", middleware.RequirePermission(constants.PermLogClear), h.Clear)
	}
}
