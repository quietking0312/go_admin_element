package model

import (
	"time"
)

// OperationLog 操作日志表
type OperationLog struct {
	ID            uint64     `db:"id" json:"id"`                         // 主键ID
	UserID        *uint64    `db:"user_id" json:"user_id"`               // 操作用户ID
	Username      *string    `db:"username" json:"username"`             // 操作用户名
	Module        *string    `db:"module" json:"module"`                 // 操作模块
	Action        *string    `db:"action" json:"action"`                 // 操作类型
	Description   *string    `db:"description" json:"description"`       // 操作描述
	RequestMethod *string    `db:"request_method" json:"request_method"` // 请求方法(GET/POST/PUT/DELETE)
	RequestURL    *string    `db:"request_url" json:"request_url"`       // 请求URL
	RequestParams *string    `db:"request_params" json:"request_params"` // 请求参数
	ResponseData  *string    `db:"response_data" json:"response_data"`   // 响应数据
	IP            *string    `db:"ip" json:"ip"`                         // 操作IP
	IPLocation    *string    `db:"ip_location" json:"ip_location"`       // IP归属地
	UserAgent     *string    `db:"user_agent" json:"user_agent"`         // 浏览器UA
	ExecuteTime   *int       `db:"execute_time" json:"execute_time"`     // 执行时长(ms)
	Status        int8       `db:"status" json:"status"`                 // 操作状态: 0-失败, 1-成功
	ErrorMsg      *string    `db:"error_msg" json:"error_msg"`           // 错误信息
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`         // 创建时间
}

// TableName 返回表名
func (OperationLog) TableName() string {
	return "operation_log"
}

// IsSuccess 检查操作是否成功
func (o *OperationLog) IsSuccess() bool {
	return o.Status == 1
}
