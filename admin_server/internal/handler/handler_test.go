package handler_test

import (
	"admin_server/internal/define"
	"admin_server/internal/utils"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"admin_server/internal/middleware"
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"admin_server/internal/router"
	"admin_server/internal/testutil"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func setupTestServer() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return router.SetupRouter()
}

func TestMain(m *testing.M) {
	// 初始化测试数据库
	if err := testutil.SetupTestDB(); err != nil {
		panic(err)
	}
	m.Run()
	_ = testutil.TeardownTestDB()
}

// ========== 认证接口测试 ==========

func TestAuthLogin(t *testing.T) {
	r := setupTestServer()

	// 先创建一个测试用户
	hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	userRepo := repo.NewUserRepo()
	_ = userRepo.Create(context.Background(), &model.User{
		Username: "admin",
		Password: string(hashed),
		Status:   1,
	})

	t.Run("登录成功", func(t *testing.T) {
		body := map[string]string{
			"username": "admin",
			"password": "admin123",
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
		assert.NotNil(t, resp["data"])
	})

	t.Run("登录失败-密码错误", func(t *testing.T) {
		body := map[string]string{
			"username": "admin",
			"password": "wrongpass",
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NotEqual(t, float64(0), resp["code"])
	})

	t.Run("参数错误", func(t *testing.T) {
		body := map[string]string{
			"username": "admin",
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, 400, w.Code)
	})
}

func TestAuthProtectedRoutes(t *testing.T) {
	r := setupTestServer()

	t.Run("无 token 访问受保护接口", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/user/list", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, 401, w.Code)
	})

	t.Run("有效 token 可访问受保护接口", func(t *testing.T) {
		token, _, err := utils.GenerateToken(1, "admin", 1, []string{"admin"}, []string{"*"})
		assert.NoError(t, err)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/user/list", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		assert.Equal(t, 200, w.Code)
	})
}

// ========== 用户接口测试 ==========

func TestUserCRUD(t *testing.T) {
	r := setupTestServer()
	token, _, _ := utils.GenerateToken(1, "admin", 1, []string{"admin"}, []string{"*"})

	t.Run("创建用户", func(t *testing.T) {
		body := map[string]interface{}{
			"username": "testuser",
			"password": "testpass123",
			"status":   1,
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/user/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取用户列表", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/user/list?page=1&page_size=10", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
		data := resp["data"].(map[string]interface{})
		assert.NotNil(t, data["list"])
	})

	t.Run("根据ID获取用户", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/user/1", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("更新用户", func(t *testing.T) {
		body := map[string]interface{}{
			"id":       1,
			"nickname": "updated",
			"status":   1,
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/api/v1/user/1", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("删除用户", func(t *testing.T) {
		// 先创建一个新用户用于删除
		body := map[string]interface{}{
			"username": "deleteuser",
			"password": "deletepass123",
			"status":   1,
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/user/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		var createResp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &createResp)
		userData := createResp["data"].(map[string]interface{})
		userID := int(userData["id"].(float64))

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("DELETE", fmt.Sprintf("/api/v1/user/%d", userID), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})
}

// ========== 角色接口测试 ==========

func TestRoleCRUD(t *testing.T) {
	r := setupTestServer()
	token, _, _ := utils.GenerateToken(1, "admin", 1, []string{"admin"}, []string{"*"})

	t.Run("创建角色", func(t *testing.T) {
		body := map[string]interface{}{
			"role_name": "测试角色",
			"role_code": "test_role",
			"status":    1,
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/role/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取角色列表", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/role/list", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取所有角色", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/role/all", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})
}

// ========== 菜单接口测试 ==========

func TestMenuCRUD(t *testing.T) {
	r := setupTestServer()
	token, _, _ := utils.GenerateToken(1, "admin", 1, []string{"admin"}, []string{"*"})

	t.Run("创建菜单", func(t *testing.T) {
		body := map[string]interface{}{
			"menu_name": "测试菜单",
			"menu_type": 1,
			"status":    1,
		}
		jsonBody, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/menu/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取菜单列表", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/menu/list", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取菜单树", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/menu/tree", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("获取菜单类型", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/menu/types", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		var resp map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})
}

// ========== JWT 上下文工具测试 ==========

func TestJWTContextHelpers(t *testing.T) {
	t.Run("从 Context 获取用户信息", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(define.ContextKeyUserID, uint64(100))
		c.Set(define.ContextKeyUsername, "tester")
		c.Set(define.ContextKeyRoleID, uint64(2))
		c.Set(define.ContextKeyRoles, []string{"admin", "editor"})

		assert.Equal(t, uint64(100), middleware.GetUserID(c))
		assert.Equal(t, "tester", middleware.GetUsername(c))
		assert.Equal(t, uint64(2), middleware.GetRoleID(c))
		assert.True(t, middleware.HasRole(c, "admin"))
		assert.True(t, middleware.HasAnyRole(c, "admin", "viewer"))
		assert.False(t, middleware.HasRole(c, "viewer"))
	})
}
