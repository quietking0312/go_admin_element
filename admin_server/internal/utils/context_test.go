package utils

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWithRequestParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	type TestParams struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Age   int    `json:"age"`
	}

	tests := []struct {
		name   string
		params interface{}
	}{
		{
			name: "struct params",
			params: TestParams{
				Name:  "张三",
				Email: "zhangsan@example.com",
				Age:   25,
			},
		},
		{
			name:   "nil params",
			params: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			// 存储参数
			ctx = WithRequestParams(ctx, tt.params)

			// 获取参数
			got := GetRequestParams(ctx)

			if tt.params == nil {
				assert.Nil(t, got)
			} else {
				assert.NotNil(t, got)
				assert.Equal(t, tt.params, got)
			}
		})
	}
}

func TestWithRequestParams_NilContext(t *testing.T) {
	// 测试 nil context 的处理
	params := map[string]string{"key": "value"}

	// 传入 nil context 应该能正常工作
	ctx := WithRequestParams(nil, params)

	got := GetRequestParams(ctx)
	assert.Equal(t, params, got)
}

func TestGetRequestParams_NilContext(t *testing.T) {
	// 从 nil context 获取应该返回 nil
	got := GetRequestParams(nil)
	assert.Nil(t, got)
}

func TestContextChain(t *testing.T) {
	// 测试 context 链式调用
	ctx := context.Background()

	// 添加 request_id
	ctx = WithRequestID(ctx, "test-request-id")

	// 添加 gin context
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ctx = WithGinContext(ctx, c)

	// 添加参数
	params := map[string]string{"name": "test"}
	ctx = WithRequestParams(ctx, params)

	// 验证所有值都能正确获取
	assert.Equal(t, "test-request-id", GetRequestID(ctx))
	assert.Equal(t, c, GetGinContext(ctx))
	assert.Equal(t, params, GetRequestParams(ctx))
}
