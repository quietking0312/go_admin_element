package middleware

import (
	"admin_server/internal/define"
	"admin_server/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuth JWT 认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "缺少认证信息",
			})
			c.Abort()
			return
		}

		// 解析 token（支持 "Bearer token" 格式）
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "认证格式错误",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 解析并验证 token
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			message := "认证失败"
			if err == utils.ErrTokenExpired {
				message = "token 已过期"
			}
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": message,
			})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set(define.ContextKeyUserID, claims.UserID)
		c.Set(define.ContextKeyUsername, claims.Username)
		c.Set(define.ContextKeyRoleID, claims.RoleID)
		c.Set(define.ContextKeyRoles, claims.Roles)
		c.Set(define.ContextKeyPermissions, claims.Permissions)
		c.Set(define.ContextKeyClaims, claims)

		c.Next()
	}
}

// GetUserID 从上下文中获取用户ID
func GetUserID(c *gin.Context) uint64 {
	userID, exists := c.Get(define.ContextKeyUserID)
	if !exists {
		return 0
	}
	if id, ok := userID.(uint64); ok {
		return id
	}
	return 0
}

// GetUsername 从上下文中获取用户名
func GetUsername(c *gin.Context) string {
	username, exists := c.Get(define.ContextKeyUsername)
	if !exists {
		return ""
	}
	if name, ok := username.(string); ok {
		return name
	}
	return ""
}

// GetRoleID 从上下文中获取角色ID
func GetRoleID(c *gin.Context) uint64 {
	roleID, exists := c.Get(define.ContextKeyRoleID)
	if !exists {
		return 0
	}
	if id, ok := roleID.(uint64); ok {
		return id
	}
	return 0
}

// GetRoles 从上下文中获取角色列表
func GetRoles(c *gin.Context) []string {
	roles, exists := c.Get(define.ContextKeyRoles)
	if !exists {
		return []string{}
	}
	if r, ok := roles.([]string); ok {
		return r
	}
	return []string{}
}

// GetClaims 从上下文中获取所有 Claims
func GetClaims(c *gin.Context) *utils.CustomClaims {
	claims, exists := c.Get(define.ContextKeyClaims)
	if !exists {
		return nil
	}
	if c, ok := claims.(*utils.CustomClaims); ok {
		return c
	}
	return nil
}

// HasRole 检查用户是否有指定角色
func HasRole(c *gin.Context, role string) bool {
	roles := GetRoles(c)
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole 检查用户是否有任意一个指定角色
func HasAnyRole(c *gin.Context, roles ...string) bool {
	userRoles := GetRoles(c)
	for _, role := range roles {
		for _, userRole := range userRoles {
			if role == userRole {
				return true
			}
		}
	}
	return false
}

// GetPermissions 从上下文中获取权限列表
func GetPermissions(c *gin.Context) []string {
	permissions, exists := c.Get(define.ContextKeyPermissions)
	if !exists {
		return []string{}
	}
	if p, ok := permissions.([]string); ok {
		return p
	}
	return []string{}
}

// HasPermission 检查用户是否有指定权限
func HasPermission(c *gin.Context, permission string) bool {
	permissions := GetPermissions(c)
	for _, p := range permissions {
		if p == permission || p == "*" || p == "admin" {
			return true
		}
	}
	return false
}
