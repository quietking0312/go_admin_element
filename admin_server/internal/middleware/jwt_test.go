package middleware

import (
	"admin_server/internal/define"
	"admin_server/internal/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestJWTAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("缺少 Authorization 头", func(t *testing.T) {
		router := gin.New()
		router.Use(JWTAuth())
		router.GET("/test", func(c *gin.Context) {
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 401, w.Code)
	})

	t.Run("错误的 Bearer 格式", func(t *testing.T) {
		router := gin.New()
		router.Use(JWTAuth())
		router.GET("/test", func(c *gin.Context) {
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Basic token123")
		router.ServeHTTP(w, req)

		assert.Equal(t, 401, w.Code)
	})

	t.Run("无效的 token", func(t *testing.T) {
		router := gin.New()
		router.Use(JWTAuth())
		router.GET("/test", func(c *gin.Context) {
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		router.ServeHTTP(w, req)

		assert.Equal(t, 401, w.Code)
	})

	t.Run("有效的 token 可通过认证", func(t *testing.T) {
		token, _, err := utils.GenerateToken(1, "admin", 1, []string{"admin"}, []string{"user:list"})
		assert.NoError(t, err)

		router := gin.New()
		router.Use(JWTAuth())
		router.GET("/test", func(c *gin.Context) {
			s := define.MustSessionFromGin(c)
			assert.Equal(t, uint64(1), s.UserID)
			assert.Equal(t, "admin", s.Username)
			assert.Equal(t, uint64(1), s.RoleID)
			assert.True(t, s.HasRole("admin"))
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
	})
}
