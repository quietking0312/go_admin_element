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

		// 将用户信息存储到 Session（基于已有 Session 增量更新，避免覆盖 request_id 等）
		s := define.MustSessionFromGin(c)
		s.UserID = claims.UserID
		s.Username = claims.Username
		s.RoleID = claims.RoleID
		s.Roles = claims.Roles
		s.Permissions = claims.Permissions
		s.Claims = claims
		utils.SetSession(c, s)

		c.Next()
	}
}
