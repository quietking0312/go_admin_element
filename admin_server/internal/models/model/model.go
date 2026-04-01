package model

import (
	"reflect"
	"strings"
	"time"
)

// Model 基础模型结构体
type Model struct {
	ID        uint64     `db:"id" json:"id"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}

// SoftDelete 软删除标记
func (m *Model) SoftDelete() {
	now := time.Now()
	m.DeletedAt = &now
}

// IsDeleted 检查是否已删除
func (m *Model) IsDeleted() bool {
	return m.DeletedAt != nil
}

// GetTableName 获取表名（通过结构体名转换）
func GetTableName(model interface{}) string {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	// 将驼峰命名转换为下划线命名
	name := t.Name()
	var result strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
