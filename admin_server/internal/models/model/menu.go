package model

import (
	"time"
)

// MenuType 菜单类型
const (
	MenuTypeDirectory = 1 // 目录
	MenuTypeMenu      = 2 // 菜单
	MenuTypeButton    = 3 // 按钮
)

// Menu 菜单权限表
type Menu struct {
	ID           uint64     `db:"id" json:"id"`                       // 主键ID
	ParentID     uint64     `db:"parent_id" json:"parent_id"`         // 父菜单ID, 0为顶级菜单
	MenuName     string     `db:"menu_name" json:"menu_name"`         // 菜单名称
	MenuCode     *string    `db:"menu_code" json:"menu_code"`         // 菜单编码(权限标识)
	Path         *string    `db:"path" json:"path"`                   // 路由路径
	Component    *string    `db:"component" json:"component"`         // 组件路径
	Icon         *string    `db:"icon" json:"icon"`                   // 菜单图标
	MenuType     int8       `db:"menu_type" json:"menu_type"`         // 菜单类型: 1-目录, 2-菜单, 3-按钮
	Permission   *string    `db:"permission" json:"permission"`       // 权限标识(如: user:add)
	SortOrder    int        `db:"sort_order" json:"sort_order"`       // 排序
	Status       int8       `db:"status" json:"status"`               // 状态: 0-禁用, 1-启用
	IsHidden     int8       `db:"is_hidden" json:"is_hidden"`         // 是否隐藏: 0-显示, 1-隐藏
	IsExternal   int8       `db:"is_external" json:"is_external"`     // 是否外链: 0-否, 1-是
	ExternalLink *string    `db:"external_link" json:"external_link"` // 外链地址
	KeepAlive    int8       `db:"keep_alive" json:"keep_alive"`       // 是否缓存: 0-否, 1-是
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`       // 创建时间
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`       // 更新时间
	DeletedAt    *time.Time `db:"deleted_at" json:"deleted_at"`       // 删除时间(软删除)
	
	// 子菜单
	Children []Menu `db:"-" json:"children,omitempty"`
}

// TableName 返回表名
func (Menu) TableName() string {
	return "menu"
}

// IsDeleted 检查是否已删除
func (m *Menu) IsDeleted() bool {
	return m.DeletedAt != nil
}

// IsEnabled 检查是否启用
func (m *Menu) IsEnabled() bool {
	return m.Status == 1
}

// IsHiddenMenu 检查是否隐藏
func (m *Menu) IsHiddenMenu() bool {
	return m.IsHidden == 1
}

// IsExternalLink 检查是否外链
func (m *Menu) IsExternalLink() bool {
	return m.IsExternal == 1
}

// IsKeepAlive 检查是否缓存
func (m *Menu) IsKeepAliveCache() bool {
	return m.KeepAlive == 1
}

// IsDirectory 检查是否是目录
func (m *Menu) IsDirectory() bool {
	return m.MenuType == MenuTypeDirectory
}

// IsMenu 检查是否是菜单
func (m *Menu) IsMenu() bool {
	return m.MenuType == MenuTypeMenu
}

// IsButton 检查是否是按钮
func (m *Menu) IsButton() bool {
	return m.MenuType == MenuTypeButton
}
