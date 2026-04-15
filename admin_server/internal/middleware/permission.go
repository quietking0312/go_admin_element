package middleware

import (
	"admin_server/internal/define"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequirePermission 检查用户是否有指定权限
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文中获取用户权限列表
		permissions, exists := c.Get(define.ContextKeyPermissions)
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
			})
			c.Abort()
			return
		}

		// 检查权限
		perms, ok := permissions.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限信息格式错误",
			})
			c.Abort()
			return
		}

		// 检查是否有指定权限
		hasPerm := false
		for _, p := range perms {
			if p == permission || p == "*" || p == "admin" {
				hasPerm = true
				break
			}
		}

		if !hasPerm {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作，需要权限: " + permission,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission 检查用户是否有任意一个指定权限
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文中获取用户权限列表
		userPerms, exists := c.Get(define.ContextKeyPermissions)
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
			})
			c.Abort()
			return
		}

		perms, ok := userPerms.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限信息格式错误",
			})
			c.Abort()
			return
		}

		// 检查是否有任意一个权限
		hasPerm := false
		for _, p := range perms {
			// 超级管理员拥有所有权限
			if p == "*" || p == "admin" || p == "super_admin" {
				hasPerm = true
				break
			}
			for _, required := range permissions {
				if p == required {
					hasPerm = true
					break
				}
			}
			if hasPerm {
				break
			}
		}

		if !hasPerm {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole 检查用户是否有指定角色
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文中获取用户角色列表
		roles, exists := c.Get(define.ContextKeyRoles)
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
			})
			c.Abort()
			return
		}

		userRoles, ok := roles.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "角色信息格式错误",
			})
			c.Abort()
			return
		}

		// 检查是否有指定角色
		hasRole := false
		for _, r := range userRoles {
			if r == role || r == "admin" || r == "super_admin" {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作，需要角色: " + role,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
