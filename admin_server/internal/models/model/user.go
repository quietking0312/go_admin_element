package model

import (
	"time"
)

// User 用户表
type User struct {
	ID            uint64     `db:"id" json:"id"`                         // 主键ID
	Username      string     `db:"username" json:"username"`             // 用户名
	Password      string     `db:"password" json:"-"`                     // 密码(加密存储)
	Nickname      *string    `db:"nickname" json:"nickname"`             // 昵称
	Email         *string    `db:"email" json:"email"`                   // 邮箱
	Phone         *string    `db:"phone" json:"phone"`                   // 手机号
	Avatar        *string    `db:"avatar" json:"avatar"`                 // 头像URL
	RoleID        *uint64    `db:"role_id" json:"role_id"`               // 角色ID
	Status        int8       `db:"status" json:"status"`                 // 状态: 0-禁用, 1-启用
	LastLoginTime *time.Time `db:"last_login_time" json:"last_login_time"` // 最后登录时间
	LastLoginIP   *string    `db:"last_login_ip" json:"last_login_ip"`   // 最后登录IP
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`         // 创建时间
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`         // 更新时间
	DeletedAt     *time.Time `db:"deleted_at" json:"deleted_at"`         // 删除时间(软删除)
	
	// 关联角色
	Role *Role `db:"-" json:"role,omitempty"`
}

// TableName 返回表名
func (User) TableName() string {
	return "user"
}

// IsDeleted 检查是否已删除
func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

// IsEnabled 检查是否启用
func (u *User) IsEnabled() bool {
	return u.Status == 1
}
