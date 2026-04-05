package storage

import "errors"

// 存储相关错误
var (
	// ErrInvalidProvider 无效的存储提供商
	ErrInvalidProvider = errors.New("invalid storage provider")

	// ErrBucketRequired 缺少 bucket 名称
	ErrBucketRequired = errors.New("bucket name is required")

	// ErrCredentialsRequired 缺少访问凭证
	ErrCredentialsRequired = errors.New("access credentials are required")

	// ErrFileNotFound 文件不存在
	ErrFileNotFound = errors.New("file not found")

	// ErrUploadFailed 上传失败
	ErrUploadFailed = errors.New("upload failed")

	// ErrDownloadFailed 下载失败
	ErrDownloadFailed = errors.New("download failed")

	// ErrDeleteFailed 删除失败
	ErrDeleteFailed = errors.New("delete failed")

	// ErrInvalidKey 无效的文件 key
	ErrInvalidKey = errors.New("invalid file key")

	// ErrPermissionDenied 权限不足
	ErrPermissionDenied = errors.New("permission denied")

	// ErrNetwork 网络错误
	ErrNetwork = errors.New("network error")

	// ErrTimeout 操作超时
	ErrTimeout = errors.New("operation timeout")
)
