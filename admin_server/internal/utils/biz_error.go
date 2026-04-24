package utils

// BizError 业务错误，支持自定义错误码
// 用于替代在 handler 里手动判断 err.Error() == "xxx" 的脆弱写法
// 在 service 层返回 BizError，handler 包装层会自动解析为 {code, message} 响应
//
// 使用示例:
//
//	if userExists {
//		return nil, utils.NewBizError(int(pb.ResponseCode_CODE_USER_EXISTS), "用户名已存在")
//	}
type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return e.Message
}

// NewBizError 创建业务错误
func NewBizError(code int, message string) *BizError {
	return &BizError{Code: code, Message: message}
}
