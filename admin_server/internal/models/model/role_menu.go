package model

import (
	"time"
)

// RoleMenu 角色菜单关联表
type RoleMenu struct {
	ID        uint64    `db:"id" json:"id"`               // 主键ID
	RoleID    uint64    `db:"role_id" json:"role_id"`     // 角色ID
	MenuID    uint64    `db:"menu_id" json:"menu_id"`     // 菜单ID
	CreatedAt time.Time `db:"created_at" json:"created_at"` // 创建时间
}

// TableName 返回表名
func (RoleMenu) TableName() string {
	return "role_menu"
}
