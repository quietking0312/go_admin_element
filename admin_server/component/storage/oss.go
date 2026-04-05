package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OSSStorage 阿里云 OSS 存储
type OSSStorage struct {
	client *oss.Client
	bucket *oss.Bucket
	config *Config
}

// NewOSSStorage 创建阿里云 OSS 存储客户端
func NewOSSStorage(cfg *Config) (*OSSStorage, error) {
	if err := cfg.ValidateConfig(); err != nil {
		return nil, err
	}

	endpoint := cfg.Endpoint
	if endpoint == "" {
		// 使用默认端点格式: oss-{region}.aliyuncs.com
		endpoint = fmt.Sprintf("oss-%s.aliyuncs.com", cfg.Region)
	}

	var client *oss.Client
	var err error

	if cfg.Token != "" {
		// 使用临时凭证
		client, err = oss.New(endpoint, cfg.AccessKey, cfg.SecretKey, oss.SecurityToken(cfg.Token))
	} else {
		client, err = oss.New(endpoint, cfg.AccessKey, cfg.SecretKey)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create oss client: %w", err)
	}

	bucket, err := client.Bucket(cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	return &OSSStorage{
		client: client,
		bucket: bucket,
		config: cfg,
	}, nil
}

// Upload 上传文件到 OSS
func (s *OSSStorage) Upload(ctx context.Context, reader io.Reader, opts *UploadOptions) (*FileInfo, error) {
	if opts == nil {
		opts = DefaultUploadOptions()
	}

	// 读取数据
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	// 生成或确定 key
	key := opts.Key
	if key == "" {
		key = GenerateKey(s.config.Prefix, opts.Filename)
	}

	// 自动检测 Content-Type
	contentType := opts.ContentType
	if contentType == "" && opts.Filename != "" {
		contentType = GetContentType(opts.Filename)
	}

	// 构建 OSS 选项
	var ossOptions []oss.Option
	if contentType != "" {
		ossOptions = append(ossOptions, oss.ContentType(contentType))
	}
	if opts.ACL != "" {
		// OSS ACL: default, public-read, public-read-write, private
		ossOptions = append(ossOptions, oss.ObjectACL(oss.ACLType(opts.ACL)))
	}
	for k, v := range opts.Metadata {
		ossOptions = append(ossOptions, oss.Meta(k, v))
	}

	// 上传
	err = s.bucket.PutObject(key, bytes.NewReader(data), ossOptions...)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	// 获取文件信息
	props, err := s.bucket.GetObjectDetailedMeta(key)
	if err != nil {
		// 获取属性失败不影响返回
		props = make(map[string][]string)
	}

	info := &FileInfo{
		Key:         key,
		URL:         s.buildURL(key),
		Size:        int64(len(data)),
		ContentType: contentType,
		ETag:        getHeaderValue(props, "Etag"),
	}

	return info, nil
}

// UploadBytes 上传字节数组
func (s *OSSStorage) UploadBytes(ctx context.Context, data []byte, opts *UploadOptions) (*FileInfo, error) {
	return s.Upload(ctx, bytes.NewReader(data), opts)
}

// UploadFile 上传本地文件
func (s *OSSStorage) UploadFile(ctx context.Context, filepath string, opts *UploadOptions) (*FileInfo, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}
	defer file.Close()

	if opts == nil {
		opts = DefaultUploadOptions()
	}
	if opts.Filename == "" {
		opts.Filename = filepath
	}

	return s.Upload(ctx, file, opts)
}

// Download 下载文件
func (s *OSSStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	body, err := s.bucket.GetObject(key)
	if err != nil {
		if ossErr, ok := err.(oss.ServiceError); ok {
			if ossErr.StatusCode == 404 {
				return nil, ErrFileNotFound
			}
		}
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}
	return body, nil
}

// Delete 删除文件
func (s *OSSStorage) Delete(ctx context.Context, key string) error {
	err := s.bucket.DeleteObject(key)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteFailed, err)
	}
	return nil
}

// GetURL 获取文件访问 URL
func (s *OSSStorage) GetURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if s.config.Private && expires > 0 {
		// 生成预签名 URL
		signedURL, err := s.bucket.SignURL(key, oss.HTTPGet, int64(expires.Seconds()))
		if err != nil {
			return "", fmt.Errorf("failed to generate signed url: %w", err)
		}
		return signedURL, nil
	}

	return s.buildURL(key), nil
}

// Exists 检查文件是否存在
func (s *OSSStorage) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := s.bucket.IsObjectExist(key)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetInfo 获取文件信息
func (s *OSSStorage) GetInfo(ctx context.Context, key string) (*FileInfo, error) {
	props, err := s.bucket.GetObjectDetailedMeta(key)
	if err != nil {
		if ossErr, ok := err.(oss.ServiceError); ok {
			if ossErr.StatusCode == 404 {
				return nil, ErrFileNotFound
			}
		}
		return nil, err
	}

	info := &FileInfo{
		Key:         key,
		URL:         s.buildURL(key),
		Size:        parseInt64(getHeaderValue(props, "Content-Length")),
		ContentType: getHeaderValue(props, "Content-Type"),
		ETag:        getHeaderValue(props, "Etag"),
	}

	return info, nil
}

// List 列出文件列表
func (s *OSSStorage) List(ctx context.Context, prefix, marker string, limit int) ([]*FileInfo, string, error) {
	if limit <= 0 {
		limit = 100
	}

	options := []oss.Option{
		oss.Prefix(prefix),
		oss.Marker(marker),
		oss.MaxKeys(limit),
	}

	result, err := s.bucket.ListObjects(options...)
	if err != nil {
		return nil, "", err
	}

	var files []*FileInfo
	for _, obj := range result.Objects {
		files = append(files, &FileInfo{
			Key:          obj.Key,
			URL:          s.buildURL(obj.Key),
			Size:         obj.Size,
			ETag:         obj.ETag,
			LastModified: obj.LastModified,
		})
	}

	nextMarker := ""
	if result.IsTruncated {
		nextMarker = result.NextMarker
	}

	return files, nextMarker, nil
}

// Close 关闭存储客户端
func (s *OSSStorage) Close() error {
	// OSS 客户端无需显式关闭
	return nil
}

// buildURL 构建访问 URL
func (s *OSSStorage) buildURL(key string) string {
	if s.config.BaseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.config.BaseURL, "/"), key)
	}
	return fmt.Sprintf("https://%s.%s/%s", s.config.Bucket, s.client.Config.Endpoint, key)
}

// getHeaderValue 从 HTTP Header 中获取值
func getHeaderValue(headers map[string][]string, key string) string {
	if values, ok := headers[key]; ok && len(values) > 0 {
		return values[0]
	}
	return ""
}

// parseInt64 解析字符串为 int64
func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	i, _ := strconv.ParseInt(s, 10, 64)
	return i
}
