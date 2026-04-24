package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"admin_server/internal/define"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("生成新的请求ID", func(t *testing.T) {
		router := gin.New()
		router.Use(RequestID())
		router.GET("/test", func(c *gin.Context) {
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		// 检查响应头中包含 X-Request-ID
		header := w.Header().Get(define.HeaderRequestID)
		assert.NotEmpty(t, header)
		assert.Len(t, header, 32) // 16字节 = 32位十六进制
	})

	t.Run("复用请求头中的请求ID", func(t *testing.T) {
		router := gin.New()
		router.Use(RequestID())
		router.GET("/test", func(c *gin.Context) {
			c.String(200, "ok")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set(define.HeaderRequestID, "existing-request-id-123")
		router.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		assert.Equal(t, "existing-request-id-123", w.Header().Get(define.HeaderRequestID))
	})

	t.Run("Context中可获取请求ID", func(t *testing.T) {
		router := gin.New()
		router.Use(RequestID())
		router.GET("/test", func(c *gin.Context) {
			rid := GetRequestID(c)
			assert.NotEmpty(t, rid)
			c.String(200, rid)
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		assert.Equal(t, w.Header().Get(define.HeaderRequestID), w.Body.String())
	})
}
