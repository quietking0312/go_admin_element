package model

import (
	"time"
)

// Role 角色表
type Role struct {
	ID          uint64     `db:"id" json:"id"`                   // 主键ID
	RoleName    string     `db:"role_name" json:"role_name"`     // 角色名称
	RoleCode    string     `db:"role_code" json:"role_code"`     // 角色编码
	Description *string    `db:"description" json:"description"` // 角色描述
	Status      int8       `db:"status" json:"status"`           // 状态: 0-禁用, 1-启用
	SortOrder   int        `db:"sort_order" json:"sort_order"`   // 排序
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`   // 创建时间
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`   // 更新时间
	DeletedAt   *time.Time `db:"deleted_at" json:"deleted_at"`   // 删除时间(软删除)
	
	// 关联菜单
	Menus []Menu `db:"-" json:"menus,omitempty"`
}

// TableName 返回表名
func (Role) TableName() string {
	return "role"
}

// IsDeleted 检查是否已删除
func (r *Role) IsDeleted() bool {
	return r.DeletedAt != nil
}

// IsEnabled 检查是否启用
func (r *Role) IsEnabled() bool {
	return r.Status == 1
}
