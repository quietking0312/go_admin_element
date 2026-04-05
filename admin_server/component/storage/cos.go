package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// COSStorage 腾讯云 COS 存储
type COSStorage struct {
	client *cos.Client
	config *Config
}

// NewCOSStorage 创建腾讯云 COS 存储客户端
func NewCOSStorage(cfg *Config) (*COSStorage, error) {
	if err := cfg.ValidateConfig(); err != nil {
		return nil, err
	}

	// 构建 COS URL
	endpoint := cfg.Endpoint
	if endpoint == "" {
		// 默认格式: https://{bucket}.cos.{region}.myqcloud.com
		endpoint = fmt.Sprintf("https://%s.cos.%s.myqcloud.com", cfg.Bucket, cfg.Region)
	}

	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	// 创建客户端
	var client *cos.Client
	if cfg.Token != "" {
		// 使用临时凭证
		client = cos.NewClient(&cos.BaseURL{BucketURL: baseURL}, &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
			Transport: &cos.AuthorizationTransport{
				SecretID:     cfg.AccessKey,
				SecretKey:    cfg.SecretKey,
				SessionToken: cfg.Token,
			},
		})
	} else {
		client = cos.NewClient(&cos.BaseURL{BucketURL: baseURL}, &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
			Transport: &cos.AuthorizationTransport{
				SecretID:  cfg.AccessKey,
				SecretKey: cfg.SecretKey,
			},
		})
	}

	return &COSStorage{
		client: client,
		config: cfg,
	}, nil
}

// Upload 上传文件到 COS
func (s *COSStorage) Upload(ctx context.Context, reader io.Reader, opts *UploadOptions) (*FileInfo, error) {
	if opts == nil {
		opts = DefaultUploadOptions()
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

	metaHeader := make(http.Header)
	for k, v := range opts.Metadata {
		metaHeader.Set(k, v)
	}

	// 构建选项
	opt := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
			XCosMetaXXX: &metaHeader,
		},
	}

	// 设置 ACL
	if opts.ACL != "" {
		// COS ACL: private, public-read, public-read-write
		opt.XCosACL = opts.ACL
	}

	var size int64
	if lr, ok := reader.(interface{ Len() int }); ok {
		size = int64(lr.Len())
	}

	// 上传
	_, err := s.client.Object.Put(ctx, key, reader, opt)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	// 获取文件信息
	info, err := s.GetInfo(ctx, key)
	if err != nil {
		// 获取信息失败不影响返回
		info = &FileInfo{
			Key:         key,
			URL:         s.buildURL(key),
			Size:        size,
			ContentType: contentType,
		}
	}

	return info, nil
}

// UploadBytes 上传字节数组
func (s *COSStorage) UploadBytes(ctx context.Context, data []byte, opts *UploadOptions) (*FileInfo, error) {
	return s.Upload(ctx, bytes.NewReader(data), opts)
}

// UploadFile 上传本地文件
func (s *COSStorage) UploadFile(ctx context.Context, filepath string, opts *UploadOptions) (*FileInfo, error) {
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
func (s *COSStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	resp, err := s.client.Object.Get(ctx, key, nil)
	if err != nil {
		if cos.IsNotFoundError(err) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}
	return resp.Body, nil
}

// Delete 删除文件
func (s *COSStorage) Delete(ctx context.Context, key string) error {
	_, err := s.client.Object.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteFailed, err)
	}
	return nil
}

// GetURL 获取文件访问 URL
func (s *COSStorage) GetURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if s.config.Private && expires > 0 {
		// 生成预签名 URL
		presignedURL, err := s.client.Object.GetPresignedURL(ctx, http.MethodGet, key,
			s.config.AccessKey, s.config.SecretKey, expires, nil)
		if err != nil {
			return "", fmt.Errorf("failed to generate presigned url: %w", err)
		}
		return presignedURL.String(), nil
	}

	return s.buildURL(key), nil
}

// Exists 检查文件是否存在
func (s *COSStorage) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Object.IsExist(ctx, key)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetInfo 获取文件信息
func (s *COSStorage) GetInfo(ctx context.Context, key string) (*FileInfo, error) {
	resp, err := s.client.Object.Head(ctx, key, nil)
	if err != nil {
		if cos.IsNotFoundError(err) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}
	var lastModified time.Time
	lastModifiedStr := resp.Header.Get("Last-Modified")
	if lastModifiedStr == "" {
		lastModified, err = time.Parse(time.RFC1123, lastModifiedStr)
		if err != nil {
			return nil, err
		}
	}
	info := &FileInfo{
		Key:          key,
		URL:          s.buildURL(key),
		Size:         resp.ContentLength,
		ContentType:  resp.Header.Get("Content-Type"),
		ETag:         resp.Header.Get("ETag"),
		LastModified: lastModified,
	}

	return info, nil
}

// List 列出文件列表
func (s *COSStorage) List(ctx context.Context, prefix, marker string, limit int) ([]*FileInfo, string, error) {
	if limit <= 0 {
		limit = 100
	}

	opt := &cos.BucketGetOptions{
		Prefix:  prefix,
		Marker:  marker,
		MaxKeys: limit,
	}

	result, _, err := s.client.Bucket.Get(ctx, opt)
	if err != nil {
		return nil, "", err
	}

	var files []*FileInfo
	for _, obj := range result.Contents {
		lastModified, _ := time.Parse(time.RFC1123, obj.LastModified)
		files = append(files, &FileInfo{
			Key:          obj.Key,
			URL:          s.buildURL(obj.Key),
			Size:         obj.Size,
			ETag:         obj.ETag,
			LastModified: lastModified,
		})
	}

	nextMarker := ""
	if result.IsTruncated {
		nextMarker = result.NextMarker
	}

	return files, nextMarker, nil
}

// Close 关闭存储客户端
func (s *COSStorage) Close() error {
	// COS 客户端无需显式关闭
	return nil
}

// buildURL 构建访问 URL
func (s *COSStorage) buildURL(key string) string {
	if s.config.BaseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.config.BaseURL, "/"), key)
	}
	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", s.config.Bucket, s.config.Region, key)
}
