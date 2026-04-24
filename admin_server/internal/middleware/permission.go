package middleware

import (
	"admin_server/internal/define"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequirePermission 检查用户是否有指定权限
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Session 中获取用户权限列表
		s := define.MustSessionFromGin(c)
		perms := s.Permissions
		if len(perms) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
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
		// 从 Session 中获取用户权限列表
		s := define.MustSessionFromGin(c)
		perms := s.Permissions
		if len(perms) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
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
		// 从 Session 中获取用户角色列表
		s := define.MustSessionFromGin(c)
		userRoles := s.Roles
		if len(userRoles) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "没有权限执行此操作",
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
