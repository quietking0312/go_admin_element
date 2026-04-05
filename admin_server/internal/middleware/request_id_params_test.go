package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsSensitiveField(t *testing.T) {
	tests := []struct {
		name     string
		field    string
		expected bool
	}{
		{"password", "password", true},
		{"Password", "Password", true},
		{"user_password", "user_password", true},
		{"passwd", "passwd", true},
		{"pwd", "pwd", true},
		{"secret", "secret", true},
		{"token", "token", true},
		{"auth_token", "auth_token", true},
		{"credit_card", "credit_card", true},
		{"card_no", "card_no", true},
		{"cvv", "cvv", true},
		{"phone", "phone", true},
		{"mobile_phone", "mobile_phone", true},
		{"email", "email", true},
		{"user_email", "user_email", true},
		{"id_card", "id_card", true},
		{"name", "name", false},
		{"age", "age", false},
		{"status", "status", false},
		{"created_at", "created_at", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isSensitiveField(tt.field)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMarshalParams(t *testing.T) {
	type UserParams struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
		Age      int    `json:"age"`
	}

	tests := []struct {
		name     string
		params   interface{}
		contains []string
		notContains []string
	}{
		{
			name: "normal struct",
			params: UserParams{
				Username: "zhangsan",
				Password: "123456",
				Email:    "zhangsan@example.com",
				Age:      25,
			},
			contains:    []string{"zhangsan", "25", "***"},
			notContains: []string{"123456", "zhangsan@example.com"},
		},
		{
			name:        "nil params",
			params:      nil,
			contains:    []string{},
			notContains: []string{},
		},
		{
			name:        "string params",
			params:      "raw string",
			contains:    []string{"raw string"},
			notContains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := marshalParams(tt.params)

			for _, s := range tt.contains {
				assert.Contains(t, result, s)
			}

			for _, s := range tt.notContains {
				assert.NotContains(t, result, s)
			}
		})
	}
}

func TestSanitizeMap(t *testing.T) {
	m := map[string]interface{}{
		"username": "zhangsan",
		"password": "secret123",
		"email":    "zhangsan@example.com",
		"age":      25,
		"nested": map[string]interface{}{
			"token": "abc123",
			"name":  "test",
		},
	}

	sanitizeMap(m)

	// 检查敏感字段被脱敏
	assert.Equal(t, "***", m["password"])
	assert.Equal(t, "***", m["email"])

	// 检查嵌套字段也被脱敏
	nestedMap := m["nested"].(map[string]interface{})
	assert.Equal(t, "***", nestedMap["token"])
	assert.Equal(t, "test", nestedMap["name"])

	// 检查非敏感字段保持不变
	assert.Equal(t, "zhangsan", m["username"])
	assert.Equal(t, 25, m["age"])
}

func TestMarshalWithReflection(t *testing.T) {
	type TestStruct struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Age      int    `json:"age"`
		private  string // 未导出字段应该被跳过
	}

	s := TestStruct{
		Name:     "test",
		Password: "secret",
		Age:      25,
		private:  "should be skipped",
	}

	result := marshalWithReflection(s)

	// 检查结果包含预期内容
	assert.Contains(t, result, "test")
	assert.Contains(t, result, "25")
	assert.Contains(t, result, "***") // password 应该被脱敏
	assert.NotContains(t, result, "secret")
	assert.NotContains(t, result, "should be skipped")
}
