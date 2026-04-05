package utils

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// ==================== 测试结构体定义 ====================

// TestUriRequest 测试 URI 参数绑定
type TestUriRequest struct {
	ID   uint64 `uri:"id" binding:"required"`
	Name string `uri:"name"`
}

// TestQueryRequest 测试 Query 参数绑定
type TestQueryRequest struct {
	Page     int    `query:"page" default:"1"`
	PageSize int    `query:"page_size" default:"10"`
	Keyword  string `query:"keyword"`
	Status   *int   `query:"status"`
}

// TestJsonRequest 测试 JSON 参数绑定
type TestJsonRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age"`
}

// TestFormRequest 测试 Form 参数绑定
type TestFormRequest struct {
	Name  string `form:"name" binding:"required"`
	Email string `form:"email" binding:"required"`
	Age   int    `form:"age" default:"18"`
}

// TestMixedRequest 测试混合参数绑定
type TestMixedRequest struct {
	ID     uint64 `uri:"id" binding:"required"`
	Name   string `json:"name" binding:"required"`
	Status int    `query:"status" default:"1"`
}

// TestFileUploadRequest 测试文件上传
type TestFileUploadRequest struct {
	Name   string                `form:"name" binding:"required"`
	Avatar *multipart.FileHeader `form:"avatar" binding:"required"`
}

// TestOptionalFileRequest 测试可选文件上传
type TestOptionalFileRequest struct {
	Name   string                `form:"name" binding:"required"`
	Avatar *multipart.FileHeader `form:"avatar"`
}

// ==================== BindRequest 测试 ====================

func TestBindRequest_URI(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		uri        string
		params     gin.Params
		wantErr    bool
		expectID   uint64
		expectName string
	}{
		{
			name:       "valid uri params",
			uri:        "/users/:id/:name",
			params:     gin.Params{{Key: "id", Value: "123"}, {Key: "name", Value: "test"}},
			wantErr:    false,
			expectID:   123,
			expectName: "test",
		},
		{
			name:    "missing required param",
			uri:     "/users/:id",
			params:  gin.Params{{Key: "id", Value: ""}},
			wantErr: true,
		},
		{
			name:    "invalid id format",
			uri:     "/users/:id",
			params:  gin.Params{{Key: "id", Value: "abc"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = tt.params

			var req TestUriRequest
			err := BindRequest(c, &req)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectID, req.ID)
				assert.Equal(t, tt.expectName, req.Name)
			}
		})
	}
}

func TestBindRequest_Query(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		query        string
		wantErr      bool
		expectPage   int
		expectSize   int
		expectKey    string
		expectStatus *int
	}{
		{
			name:       "valid query params",
			query:      "page=2&page_size=20&keyword=test",
			wantErr:    false,
			expectPage: 2,
			expectSize: 20,
			expectKey:  "test",
		},
		{
			name:       "default values",
			query:      "",
			wantErr:    false,
			expectPage: 1,
			expectSize: 10,
			expectKey:  "",
		},
		{
			name:       "with status",
			query:      "status=1",
			wantErr:    false,
			expectPage: 1,
			expectSize: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/test?" + tt.query)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			var req TestQueryRequest
			err := BindRequest(c, &req)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectPage, req.Page)
				assert.Equal(t, tt.expectSize, req.PageSize)
				assert.Equal(t, tt.expectKey, req.Keyword)
			}
		})
	}
}

func TestBindRequest_JSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		jsonBody string
		wantErr  bool
	}{
		{
			name:     "valid json",
			jsonBody: `{"username": "admin", "email": "admin@example.com", "age": 25}`,
			wantErr:  false,
		},
		{
			name:     "missing required field",
			jsonBody: `{"username": "admin"}`,
			wantErr:  true,
		},
		{
			name:     "invalid email",
			jsonBody: `{"username": "admin", "email": "invalid"}`,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.jsonBody))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			var obj TestJsonRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "admin", obj.Username)
				assert.Equal(t, "admin@example.com", obj.Email)
				assert.Equal(t, 25, obj.Age)
			}
		})
	}
}

func TestBindRequest_Form(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name      string
		formData  map[string]string
		wantErr   bool
		expectAge int
	}{
		{
			name:      "valid form",
			formData:  map[string]string{"name": "张三", "email": "zhangsan@example.com", "age": "25"},
			wantErr:   false,
			expectAge: 25,
		},
		{
			name:      "default age",
			formData:  map[string]string{"name": "张三", "email": "zhangsan@example.com"},
			wantErr:   false,
			expectAge: 18,
		},
		{
			name:     "missing required",
			formData: map[string]string{"name": "张三"},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			form := url.Values{}
			for k, v := range tt.formData {
				form.Set(k, v)
			}

			req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			c.Request = req

			var obj TestFormRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "张三", obj.Name)
				assert.Equal(t, tt.expectAge, obj.Age)
			}
		})
	}
}

func TestBindRequest_Mixed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		params       gin.Params
		query        string
		jsonBody     string
		wantErr      bool
		expectID     uint64
		expectName   string
		expectStatus int
	}{
		{
			name:         "all params valid",
			params:       gin.Params{{Key: "id", Value: "123"}},
			query:        "status=2",
			jsonBody:     `{"name": "test"}`,
			wantErr:      false,
			expectID:     123,
			expectName:   "test",
			expectStatus: 2,
		},
		{
			name:         "default status",
			params:       gin.Params{{Key: "id", Value: "456"}},
			query:        "",
			jsonBody:     `{"name": "hello"}`,
			wantErr:      false,
			expectID:     456,
			expectName:   "hello",
			expectStatus: 1,
		},
		{
			name:     "missing required json",
			params:   gin.Params{{Key: "id", Value: "123"}},
			query:    "",
			jsonBody: `{}`,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = tt.params

			u, _ := url.Parse("/test?" + tt.query)
			req := httptest.NewRequest(http.MethodPut, u.String(), bytes.NewBufferString(tt.jsonBody))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			var obj TestMixedRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectID, obj.ID)
				assert.Equal(t, tt.expectName, obj.Name)
				assert.Equal(t, tt.expectStatus, obj.Status)
			}
		})
	}
}

func TestBindRequest_FileUpload(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name      string
		withFile  bool
		withName  bool
		wantErr   bool
		expectErr string
	}{
		{
			name:     "valid file upload",
			withFile: true,
			withName: true,
			wantErr:  false,
		},
		{
			name:      "missing file",
			withFile:  false,
			withName:  true,
			wantErr:   true,
			expectErr: "avatar",
		},
		{
			name:      "missing name",
			withFile:  true,
			withName:  false,
			wantErr:   true,
			expectErr: "name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// 构建 multipart form
			var b bytes.Buffer
			writer := multipart.NewWriter(&b)

			if tt.withName {
				writer.WriteField("name", "test.jpg")
			}

			if tt.withFile {
				part, _ := writer.CreateFormFile("avatar", "avatar.jpg")
				part.Write([]byte("fake image content"))
			}

			writer.Close()

			req := httptest.NewRequest(http.MethodPost, "/upload", &b)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			c.Request = req

			var obj TestFileUploadRequest
			err := BindRequestWithFile(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectErr != "" {
					assert.Contains(t, err.Error(), tt.expectErr)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, obj.Avatar)
				assert.Equal(t, "test.jpg", obj.Name)
			}
		})
	}
}

func TestBindRequest_OptionalFile(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		withFile bool
		wantErr  bool
	}{
		{
			name:     "with optional file",
			withFile: true,
			wantErr:  false,
		},
		{
			name:     "without optional file",
			withFile: false,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			var b bytes.Buffer
			writer := multipart.NewWriter(&b)
			writer.WriteField("name", "test")

			if tt.withFile {
				part, _ := writer.CreateFormFile("avatar", "avatar.jpg")
				part.Write([]byte("fake image content"))
			}

			writer.Close()

			req := httptest.NewRequest(http.MethodPost, "/upload", &b)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			c.Request = req

			var obj TestOptionalFileRequest
			err := BindRequestWithFile(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "test", obj.Name)
				if tt.withFile {
					assert.NotNil(t, obj.Avatar)
				} else {
					assert.Nil(t, obj.Avatar)
				}
			}
		})
	}
}

// ==================== MustBindRequest 测试 ====================

func TestMustBindRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		jsonBody   string
		expectOK   bool
		expectCode int
	}{
		{
			name:       "valid request",
			jsonBody:   `{"username": "admin", "email": "admin@example.com"}`,
			expectOK:   true,
			expectCode: 200,
		},
		{
			name:       "invalid request",
			jsonBody:   `{"username": "admin"}`,
			expectOK:   false,
			expectCode: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.jsonBody))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			var obj TestJsonRequest
			ok := MustBindRequest(c, &obj)

			assert.Equal(t, tt.expectOK, ok)
			assert.Equal(t, tt.expectCode, w.Code)
		})
	}
}

// ==================== 便捷函数测试 ====================

func TestParamUint64(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name      string
		param     string
		wantValue uint64
		wantErr   bool
	}{
		{
			name:      "valid uint64",
			param:     "123",
			wantValue: 123,
			wantErr:   false,
		},
		{
			name:    "invalid number",
			param:   "abc",
			wantErr: true,
		},
		{
			name:    "negative number",
			param:   "-1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = gin.Params{{Key: "id", Value: tt.param}}

			value, err := ParamUint64(c, "id")

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantValue, value)
			}
		})
	}
}

func TestMustParamUint64(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		param      string
		expectOK   bool
		expectCode int
	}{
		{
			name:       "valid uint64",
			param:      "123",
			expectOK:   true,
			expectCode: 200,
		},
		{
			name:       "invalid number",
			param:      "abc",
			expectOK:   false,
			expectCode: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = gin.Params{{Key: "id", Value: tt.param}}

			value, ok := MustParamUint64(c, "id")

			assert.Equal(t, tt.expectOK, ok)
			assert.Equal(t, tt.expectCode, w.Code)
			if tt.expectOK {
				assert.Equal(t, uint64(123), value)
			}
		})
	}
}

func TestQueryInt(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		queryValue   string
		defaultValue int
		expectResult int
	}{
		{
			name:         "valid int",
			queryValue:   "10",
			defaultValue: 1,
			expectResult: 10,
		},
		{
			name:         "empty returns default",
			queryValue:   "",
			defaultValue: 1,
			expectResult: 1,
		},
		{
			name:         "invalid returns default",
			queryValue:   "abc",
			defaultValue: 1,
			expectResult: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/test?page=" + tt.queryValue)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			result := QueryInt(c, "page", tt.defaultValue)
			assert.Equal(t, tt.expectResult, result)
		})
	}
}

func TestQueryUint64(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		queryValue   string
		defaultValue uint64
		expectResult uint64
	}{
		{
			name:         "valid uint64",
			queryValue:   "100",
			defaultValue: 0,
			expectResult: 100,
		},
		{
			name:         "empty returns default",
			queryValue:   "",
			defaultValue: 0,
			expectResult: 0,
		},
		{
			name:         "negative returns default",
			queryValue:   "-1",
			defaultValue: 0,
			expectResult: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/test?id=" + tt.queryValue)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			result := QueryUint64(c, "id", tt.defaultValue)
			assert.Equal(t, tt.expectResult, result)
		})
	}
}

func TestQueryArray(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		queryValue   string
		expectResult []string
	}{
		{
			name:         "comma separated",
			queryValue:   "a,b,c",
			expectResult: []string{"a", "b", "c"},
		},
		{
			name:         "empty value",
			queryValue:   "",
			expectResult: []string{},
		},
		{
			name:         "single value",
			queryValue:   "a",
			expectResult: []string{"a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/test?tags=" + tt.queryValue)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			result := QueryArray(c, "tags")
			assert.Equal(t, tt.expectResult, result)
		})
	}
}

func TestQueryIntArray(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		queryValue   string
		expectResult []int
	}{
		{
			name:         "comma separated ints",
			queryValue:   "1,2,3",
			expectResult: []int{1, 2, 3},
		},
		{
			name:         "mixed valid invalid",
			queryValue:   "1,abc,3",
			expectResult: []int{1, 3},
		},
		{
			name:         "empty value",
			queryValue:   "",
			expectResult: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/test?ids=" + tt.queryValue)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			result := QueryIntArray(c, "ids")
			assert.Equal(t, tt.expectResult, result)
		})
	}
}

// ==================== 实际场景测试 ====================

// 模拟真实的用户创建请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=100"`
	Email    string `json:"email" binding:"omitempty,email"`
	Status   int    `json:"status" default:"1"`
}

// 模拟真实的用户更新请求（混合参数）
type UpdateUserRequest struct {
	ID       uint64  `uri:"id" binding:"required"`
	Nickname *string `json:"nickname"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Status   int     `query:"status" default:"1"`
}

// 模拟真实的列表查询请求
type ListUserRequest struct {
	Page     int    `query:"page" default:"1"`
	PageSize int    `query:"page_size" default:"10"`
	Keyword  string `query:"keyword"`
	Status   *int   `query:"status"`
}

func TestRealWorld_CreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		jsonBody string
		wantErr  bool
	}{
		{
			name:     "valid create user",
			jsonBody: `{"username": "admin", "password": "123456", "email": "admin@example.com"}`,
			wantErr:  false,
		},
		{
			name:     "missing username",
			jsonBody: `{"password": "123456"}`,
			wantErr:  true,
		},
		{
			name:     "short password",
			jsonBody: `{"username": "admin", "password": "123"}`,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(tt.jsonBody))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			var obj CreateUserRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "admin", obj.Username)
				assert.Equal(t, "123456", obj.Password)
			}
		})
	}
}

func TestRealWorld_UpdateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		id         string
		query      string
		jsonBody   string
		wantErr    bool
		expectID   uint64
		expectName string
		expectMail string
	}{
		{
			name:       "valid update",
			id:         "123",
			query:      "",
			jsonBody:   `{"nickname": "NewName", "email": "new@example.com"}`,
			wantErr:    false,
			expectID:   123,
			expectName: "NewName",
			expectMail: "new@example.com",
		},
		{
			name:     "invalid id",
			id:       "abc",
			query:    "",
			jsonBody: `{"nickname": "NewName"}`,
			wantErr:  true,
		},
		{
			name:     "invalid email",
			id:       "123",
			query:    "",
			jsonBody: `{"email": "invalid-email"}`,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = gin.Params{{Key: "id", Value: tt.id}}

			u, _ := url.Parse("/users/" + tt.id + "?" + tt.query)
			req := httptest.NewRequest(http.MethodPut, u.String(), bytes.NewBufferString(tt.jsonBody))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			var obj UpdateUserRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectID, obj.ID)
				if obj.Nickname != nil {
					assert.Equal(t, tt.expectName, *obj.Nickname)
				}
				if obj.Email != nil {
					assert.Equal(t, tt.expectMail, *obj.Email)
				}
			}
		})
	}
}

func TestRealWorld_ListUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		query        string
		wantErr      bool
		expectPage   int
		expectSize   int
		expectKey    string
		expectStatus *int
	}{
		{
			name:       "default params",
			query:      "",
			wantErr:    false,
			expectPage: 1,
			expectSize: 10,
		},
		{
			name:       "custom params",
			query:      "page=2&page_size=20&keyword=test&status=1",
			wantErr:    false,
			expectPage: 2,
			expectSize: 20,
			expectKey:  "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			u, _ := url.Parse("/users?" + tt.query)
			c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

			var obj ListUserRequest
			err := BindRequest(c, &obj)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectPage, obj.Page)
				assert.Equal(t, tt.expectSize, obj.PageSize)
				assert.Equal(t, tt.expectKey, obj.Keyword)
			}
		})
	}
}

// ==================== 集成测试 ====================

func TestIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	// 创建用户
	router.POST("/users", func(c *gin.Context) {
		var req CreateUserRequest
		if !MustBindRequest(c, &req) {
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": req,
		})
	})

	// 更新用户
	router.PUT("/users/:id", func(c *gin.Context) {
		var req UpdateUserRequest
		if !MustBindRequest(c, &req) {
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"id":       req.ID,
				"nickname": req.Nickname,
				"email":    req.Email,
				"status":   req.Status,
			},
		})
	})

	// 用户列表
	router.GET("/users", func(c *gin.Context) {
		var req ListUserRequest
		if !MustBindRequest(c, &req) {
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": req,
		})
	})

	// 文件上传
	router.POST("/upload", func(c *gin.Context) {
		type UploadRequest struct {
			Name   string                `form:"name" binding:"required"`
			Avatar *multipart.FileHeader `form:"avatar" binding:"required"`
		}

		var req UploadRequest
		if !MustBindRequestWithFile(c, &req) {
			return
		}

		// 读取文件内容
		file, _ := req.Avatar.Open()
		content, _ := io.ReadAll(file)
		file.Close()

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"name":     req.Name,
				"filename": req.Avatar.Filename,
				"size":     req.Avatar.Size,
				"content":  string(content),
			},
		})
	})

	t.Run("create user success", func(t *testing.T) {
		jsonData := `{"username": "admin", "password": "123456", "email": "admin@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
	})

	t.Run("create user fail - missing field", func(t *testing.T) {
		jsonData := `{"username": "admin"}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("update user success", func(t *testing.T) {
		jsonData := `{"nickname": "Admin"}`
		req := httptest.NewRequest(http.MethodPut, "/users/123", bytes.NewBufferString(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, float64(123), data["id"])
	})

	t.Run("list users", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?page=2&page_size=20&keyword=test", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, float64(2), data["Page"])
		assert.Equal(t, float64(20), data["PageSize"])
		assert.Equal(t, "test", data["Keyword"])
	})

	t.Run("upload file", func(t *testing.T) {
		var b bytes.Buffer
		writer := multipart.NewWriter(&b)
		writer.WriteField("name", "test.jpg")
		part, _ := writer.CreateFormFile("avatar", "avatar.png")
		part.Write([]byte("fake image data"))
		writer.Close()

		req := httptest.NewRequest(http.MethodPost, "/upload", &b)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, float64(0), resp["code"])
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, "test.jpg", data["name"])
		assert.Equal(t, "avatar.png", data["filename"])
	})
}

// ==================== 性能测试 ====================

func BenchmarkBindRequest_JSON(b *testing.B) {
	gin.SetMode(gin.TestMode)

	jsonData := `{"username": "admin", "email": "admin@example.com", "age": 25}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(jsonData))
		req.Header.Set("Content-Type", "application/json")
		c.Request = req

		var obj TestJsonRequest
		BindRequest(c, &obj)
	}
}

func BenchmarkBindRequest_Query(b *testing.B) {
	gin.SetMode(gin.TestMode)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		u, _ := url.Parse("/test?page=2&page_size=20&keyword=test")
		c.Request = httptest.NewRequest(http.MethodGet, u.String(), nil)

		var obj TestQueryRequest
		BindRequest(c, &obj)
	}
}

func BenchmarkParamUint64(b *testing.B) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "123456"}}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParamUint64(c, "id")
	}
}
