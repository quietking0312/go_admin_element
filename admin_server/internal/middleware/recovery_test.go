package middleware

import (
	"admin_server/internal/handler/pb"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRecovery(t *testing.T) {
	// 设置 gin 为测试模式
	gin.SetMode(gin.TestMode)

	t.Run("正常请求不触发 recovery", func(t *testing.T) {
		router := gin.New()
		router.Use(Recovery())
		router.GET("/test", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "ok"})
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		assert.Contains(t, w.Body.String(), "ok")
	})

	t.Run("panic 被 recovery 捕获", func(t *testing.T) {
		router := gin.New()
		router.Use(RequestID()) // 先添加 RequestID 中间件
		router.Use(Recovery())
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/panic", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 500, w.Code)
		assert.Contains(t, w.Body.String(), "服务器内部错误")
		assert.Contains(t, w.Body.String(), "code")
		// 验证返回的状态码是内部错误码
		assert.Contains(t, w.Body.String(), string(rune(pb.ResponseCode_CODE_INTERNAL_ERROR)))
	})

	t.Run("包含 request_id 的 panic 恢复", func(t *testing.T) {
		router := gin.New()
		router.Use(RequestID())
		router.Use(Recovery())
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic with request id")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/panic", nil)
		req.Header.Set("X-Request-ID", "test-request-id-123")
		router.ServeHTTP(w, req)

		assert.Equal(t, 500, w.Code)
		assert.Contains(t, w.Body.String(), "test-request-id-123")
	})
}

func TestRecoveryWithConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("不打印堆栈", func(t *testing.T) {
		config := RecoveryConfig{
			PrintStack: false,
			StackSize:  4096,
			SkipFrames: 3,
		}

		router := gin.New()
		router.Use(RecoveryWithConfig(config))
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic no stack")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/panic", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, 500, w.Code)
		assert.Contains(t, w.Body.String(), "服务器内部错误")
	})
}

func TestSafeHandler(t *testing.T) {
	t.Run("正常执行", func(t *testing.T) {
		err := SafeHandler(func() error {
			return nil
		})
		assert.NoError(t, err)
	})

	t.Run("捕获 panic", func(t *testing.T) {
		err := SafeHandler(func() error {
			panic("test panic")
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "panic: test panic")
	})
}

func TestSafeGo(t *testing.T) {
	t.Run("安全执行 goroutine", func(t *testing.T) {
		done := make(chan bool)
		SafeGo(func() {
			done <- true
		})
		<-done
	})

	t.Run("捕获 goroutine panic", func(t *testing.T) {
		// 这个测试主要验证不会导致测试崩溃
		// 实际的 panic 恢复日志会在控制台输出
		SafeGo(func() {
			panic("goroutine panic")
		})
		// 给一点时间让 goroutine 执行
		time.Sleep(100 * time.Millisecond)
	})
}
