// Package storage 提供多云存储统一接口
// 支持腾讯云 COS、阿里云 OSS、AWS S3、UCloud UFile
package storage

import (
	"context"
	"io"
	"time"
)

// Provider 存储提供商类型
type Provider string

const (
	// ProviderCOS 腾讯云 COS
	ProviderCOS Provider = "cos"
	// ProviderOSS 阿里云 OSS
	ProviderOSS Provider = "oss"
	// ProviderS3 AWS S3
	ProviderS3 Provider = "s3"
	// ProviderUFile UCloud UFile
	ProviderUFile Provider = "ufile"
)

// Config 存储配置
type Config struct {
	// Provider 存储提供商
	Provider Provider `json:"provider" yaml:"provider"`
	// Region 地域/区域
	Region string `json:"region" yaml:"region"`
	// Bucket 存储桶名称
	Bucket string `json:"bucket" yaml:"bucket"`
	// Endpoint 自定义端点（可选）
	Endpoint string `json:"endpoint" yaml:"endpoint"`
	// AccessKey 访问密钥 ID
	AccessKey string `json:"access_key" yaml:"access_key"`
	// SecretKey 访问密钥 Secret
	SecretKey string `json:"secret_key" yaml:"secret_key"`
	// Token 临时凭证 Token（可选）
	Token string `json:"token" yaml:"token"`
	// BaseURL CDN 基础 URL（可选，用于返回访问链接）
	BaseURL string `json:"base_url" yaml:"base_url"`
	// Prefix 文件路径前缀（可选）
	Prefix string `json:"prefix" yaml:"prefix"`
	// Private 是否为私有 bucket
	Private bool `json:"private" yaml:"private"`
	// Timeout 操作超时时间（秒）
	Timeout int `json:"timeout" yaml:"timeout"`
}

// FileInfo 文件信息
type FileInfo struct {
	// Key 文件在存储桶中的键（路径）
	Key string `json:"key"`
	// URL 文件访问 URL
	URL string `json:"url"`
	// Size 文件大小（字节）
	Size int64 `json:"size"`
	// ContentType 文件 MIME 类型
	ContentType string `json:"content_type"`
	// ETag 文件 ETag
	ETag string `json:"etag"`
	// LastModified 最后修改时间
	LastModified time.Time `json:"last_modified"`
}

// UploadOptions 上传选项
type UploadOptions struct {
	// ContentType 文件 MIME 类型（可选，自动检测）
	ContentType string
	// Filename 原始文件名（用于生成 Key）
	Filename string
	// Key 自定义文件路径（优先级高于 Filename）
	Key string
	// Metadata 自定义元数据
	Metadata map[string]string
	// ACL 访问权限（如：private, public-read）
	ACL string
	// Expires 预签名 URL 过期时间
	Expires time.Duration
}

// Storage 存储接口
type Storage interface {
	// Upload 上传文件
	// ctx: 上下文
	// reader: 文件内容读取器
	// opts: 上传选项
	// 返回文件信息和错误
	Upload(ctx context.Context, reader io.Reader, opts *UploadOptions) (*FileInfo, error)

	// UploadBytes 上传字节数组（便捷方法）
	UploadBytes(ctx context.Context, data []byte, opts *UploadOptions) (*FileInfo, error)

	// UploadFile 上传本地文件（便捷方法）
	UploadFile(ctx context.Context, filepath string, opts *UploadOptions) (*FileInfo, error)

	// Download 下载文件
	// 返回文件内容读取器和错误
	Download(ctx context.Context, key string) (io.ReadCloser, error)

	// Delete 删除文件
	Delete(ctx context.Context, key string) error

	// GetURL 获取文件访问 URL
	// 对于私有 bucket，返回预签名 URL
	GetURL(ctx context.Context, key string, expires time.Duration) (string, error)

	// Exists 检查文件是否存在
	Exists(ctx context.Context, key string) (bool, error)

	// GetInfo 获取文件信息
	GetInfo(ctx context.Context, key string) (*FileInfo, error)

	// List 列出文件列表
	// prefix: 前缀筛选
	// marker: 分页标记
	// limit: 返回数量限制
	List(ctx context.Context, prefix, marker string, limit int) ([]*FileInfo, string, error)

	// Close 关闭存储客户端
	Close() error
}

// ValidateConfig 验证配置
func (c *Config) ValidateConfig() error {
	if c.Provider == "" {
		return ErrInvalidProvider
	}
	if c.Bucket == "" {
		return ErrBucketRequired
	}
	if c.AccessKey == "" || c.SecretKey == "" {
		return ErrCredentialsRequired
	}
	return nil
}

// DefaultUploadOptions 默认上传选项
func DefaultUploadOptions() *UploadOptions {
	return &UploadOptions{
		ContentType: "application/octet-stream",
		Metadata:    make(map[string]string),
		ACL:         "",
		Expires:     0,
	}
}
