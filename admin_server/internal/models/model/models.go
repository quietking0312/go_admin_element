package model

import "time"

// User 用户表
type User struct {
	Id            uint64     `db:"id" json:"id"`
	Username      string     `db:"username" json:"username"`
	Password      string     `db:"password" json:"password,omitempty"`
	Nickname      string     `db:"nickname" json:"nickname,omitempty"`
	Email         string     `db:"email" json:"email,omitempty"`
	Phone         string     `db:"phone" json:"phone,omitempty"`
	Avatar        string     `db:"avatar" json:"avatar,omitempty"`
	RoleId        uint64     `db:"role_id" json:"role_id,omitempty"`
	Status        int8       `db:"status" json:"status"`
	LastLoginTime *time.Time `db:"last_login_time" json:"last_login_time,omitempty"`
	LastLoginIp   string     `db:"last_login_ip" json:"last_login_ip,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}

// Role 角色表
type Role struct {
	Id          uint64     `db:"id" json:"id"`
	RoleName    string     `db:"role_name" json:"role_name"`
	RoleCode    string     `db:"role_code" json:"role_code"`
	Description string     `db:"description" json:"description,omitempty"`
	Status      int8       `db:"status" json:"status"`
	SortOrder   int        `db:"sort_order" json:"sort_order"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}

// Menu 菜单权限表
type Menu struct {
	Id           uint64     `db:"id" json:"id"`
	ParentId     uint64     `db:"parent_id" json:"parent_id"`
	MenuName     string     `db:"menu_name" json:"menu_name"`
	MenuCode     string     `db:"menu_code" json:"menu_code,omitempty"`
	Path         string     `db:"path" json:"path,omitempty"`
	Component    string     `db:"component" json:"component,omitempty"`
	Icon         string     `db:"icon" json:"icon,omitempty"`
	MenuType     int8       `db:"menu_type" json:"menu_type"`
	Permission   string     `db:"permission" json:"permission,omitempty"`
	SortOrder    int        `db:"sort_order" json:"sort_order"`
	Status       int8       `db:"status" json:"status"`
	IsHidden     int8       `db:"is_hidden" json:"is_hidden"`
	IsExternal   int8       `db:"is_external" json:"is_external"`
	ExternalLink string     `db:"external_link" json:"external_link,omitempty"`
	KeepAlive    int8       `db:"keep_alive" json:"keep_alive"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
	// 非数据库字段
	Children []*Menu `db:"children" json:"children,omitempty"`
}

// RoleMenu 角色菜单关联表
type RoleMenu struct {
	Id        uint64    `db:"id" json:"id"`
	RoleId    uint64    `db:"role_id" json:"role_id"`
	MenuId    uint64    `db:"menu_id" json:"menu_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// OperationLog 操作日志表
type OperationLog struct {
	Id            uint64    `db:"id" json:"id"`
	UserId        uint64    `db:"user_id" json:"user_id,omitempty"`
	Username      string    `db:"username" json:"username,omitempty"`
	Module        string    `db:"module" json:"module,omitempty"`
	Action        string    `db:"action" json:"action,omitempty"`
	Description   string    `db:"description" json:"description,omitempty"`
	RequestMethod string    `db:"request_method" json:"request_method,omitempty"`
	RequestUrl    string    `db:"request_url" json:"request_url,omitempty"`
	RequestParams string    `db:"request_params" json:"request_params,omitempty"`
	ResponseData  string    `db:"response_data" json:"response_data,omitempty"`
	Ip            string    `db:"ip" json:"ip,omitempty"`
	IpLocation    string    `db:"ip_location" json:"ip_location,omitempty"`
	UserAgent     string    `db:"user_agent" json:"user_agent,omitempty"`
	ExecuteTime   int       `db:"execute_time" json:"execute_time,omitempty"`
	Status        int8      `db:"status" json:"status"`
	ErrorMsg      string    `db:"error_msg" json:"error_msg,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
