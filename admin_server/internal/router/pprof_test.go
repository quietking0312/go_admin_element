package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestIsLocalIP(t *testing.T) {
	tests := []struct {
		name     string
		ip       string
		expected bool
	}{
		{"IPv4 localhost", "127.0.0.1", true},
		{"IPv4 local network", "127.0.0.2", true},
		{"IPv6 localhost", "::1", true},
		{"IPv6 localhost bracket", "[::1]", true},
		{"IPv4 private", "192.168.1.1", false},
		{"IPv4 public", "8.8.8.8", false},
		{"IPv6 public", "2001:4860:4860::8888", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isLocalIP(tt.ip)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPprofAccessControl(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("本地访问允许", func(t *testing.T) {
		router := gin.New()
		RegisterPprofRoutes(router)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/debug/pprof/", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		router.ServeHTTP(w, req)

		// 本地访问应该返回 200，而不是 403
		assert.NotEqual(t, 403, w.Code)
	})

	t.Run("外部访问被拒绝", func(t *testing.T) {
		router := gin.New()
		RegisterPprofRoutes(router)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/debug/pprof/", nil)
		req.RemoteAddr = "8.8.8.8:12345"
		req.Header.Set("X-Forwarded-For", "8.8.8.8")
		router.ServeHTTP(w, req)

		// 外部访问应该返回 403
		assert.Equal(t, 403, w.Code)
	})
}

func TestPprofEnabled(t *testing.T) {
	originalMode := gin.Mode()
	defer gin.SetMode(originalMode)

	t.Run("debug 模式启用", func(t *testing.T) {
		gin.SetMode(gin.DebugMode)
		assert.True(t, PprofEnabled())
	})

	t.Run("release 模式禁用", func(t *testing.T) {
		gin.SetMode(gin.ReleaseMode)
		assert.False(t, PprofEnabled())
	})

	t.Run("test 模式禁用", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		assert.False(t, PprofEnabled())
	})
}

func TestRegisterPprofRoutes(t *testing.T) {
	gin.SetMode(gin.DebugMode)
	router := gin.New()
	RegisterPprofRoutes(router)

	// 测试各个路由是否注册成功
	routes := []string{
		"/debug/pprof/",
		"/debug/pprof/heap",
		"/debug/pprof/goroutine",
		"/debug/pprof/block",
		"/debug/pprof/mutex",
		"/debug/pprof/allocs",
		"/debug/pprof/threadcreate",
		"/debug/pprof/cmdline",
		"/debug/pprof/symbol",
	}

	for _, route := range routes {
		t.Run("route "+route, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", route, nil)
			req.RemoteAddr = "127.0.0.1:12345"
			router.ServeHTTP(w, req)

			// 只要不是 404，说明路由已注册
			assert.NotEqual(t, 404, w.Code, "Route %s should be registered", route)
		})
	}
}
