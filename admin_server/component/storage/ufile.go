package storage

import (
	"bytes"
	"context"
	_ "encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// UFileStorage UCloud UFile 存储
type UFileStorage struct {
	publicKey  string
	privateKey string
	bucket     string
	region     string
	endpoint   string
	baseURL    string
	client     *http.Client
	config     *Config
}

// NewUFileStorage 创建 UCloud UFile 存储客户端
func NewUFileStorage(cfg *Config) (*UFileStorage, error) {
	if err := cfg.ValidateConfig(); err != nil {
		return nil, err
	}

	endpoint := cfg.Endpoint
	if endpoint == "" {
		// UFile 默认端点: http://{bucket}.ufile.ucloud.cn
		endpoint = fmt.Sprintf("http://%s.ufile.ucloud.cn", cfg.Bucket)
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = endpoint
	}

	return &UFileStorage{
		publicKey:  cfg.AccessKey,
		privateKey: cfg.SecretKey,
		bucket:     cfg.Bucket,
		region:     cfg.Region,
		endpoint:   endpoint,
		baseURL:    baseURL,
		client:     &http.Client{Timeout: time.Duration(cfg.Timeout) * time.Second},
		config:     cfg,
	}, nil
}

// Upload 上传文件到 UFile
func (s *UFileStorage) Upload(ctx context.Context, reader io.Reader, opts *UploadOptions) (*FileInfo, error) {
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

	// 构建请求 URL
	url := fmt.Sprintf("%s/%s", s.endpoint, key)

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	// 设置 Header
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", s.generateAuth(key))

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status=%d, body=%s", ErrUploadFailed, resp.StatusCode, string(body))
	}

	info := &FileInfo{
		Key:         key,
		URL:         s.buildURL(key),
		Size:        int64(len(data)),
		ContentType: contentType,
	}

	return info, nil
}

// UploadBytes 上传字节数组
func (s *UFileStorage) UploadBytes(ctx context.Context, data []byte, opts *UploadOptions) (*FileInfo, error) {
	return s.Upload(ctx, bytes.NewReader(data), opts)
}

// UploadFile 上传本地文件
func (s *UFileStorage) UploadFile(ctx context.Context, filepath string, opts *UploadOptions) (*FileInfo, error) {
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
func (s *UFileStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	url := fmt.Sprintf("%s/%s", s.endpoint, key)
	if s.config.Private {
		url = s.generatePrivateURL(key, time.Hour)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, ErrFileNotFound
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%w: status=%d", ErrDownloadFailed, resp.StatusCode)
	}

	return resp.Body, nil
}

// Delete 删除文件
func (s *UFileStorage) Delete(ctx context.Context, key string) error {
	url := fmt.Sprintf("%s/%s", s.endpoint, key)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", s.generateAuth(key))

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: status=%d", ErrDeleteFailed, resp.StatusCode)
	}

	return nil
}

// GetURL 获取文件访问 URL
func (s *UFileStorage) GetURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if s.config.Private {
		return s.generatePrivateURL(key, expires), nil
	}
	return s.buildURL(key), nil
}

// Exists 检查文件是否存在
func (s *UFileStorage) Exists(ctx context.Context, key string) (bool, error) {
	url := fmt.Sprintf("%s/%s", s.endpoint, key)
	if s.config.Private {
		url = s.generatePrivateURL(key, time.Hour)
	}

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// GetInfo 获取文件信息
func (s *UFileStorage) GetInfo(ctx context.Context, key string) (*FileInfo, error) {
	url := fmt.Sprintf("%s/%s", s.endpoint, key)
	if s.config.Private {
		url = s.generatePrivateURL(key, time.Hour)
	}

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrFileNotFound
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get file info: status=%d", resp.StatusCode)
	}

	info := &FileInfo{
		Key:         key,
		URL:         s.buildURL(key),
		Size:        resp.ContentLength,
		ContentType: resp.Header.Get("Content-Type"),
		ETag:        resp.Header.Get("ETag"),
	}

	return info, nil
}

// List 列出文件列表
// UFile 需要调用 API，这里简化实现
func (s *UFileStorage) List(ctx context.Context, prefix, marker string, limit int) ([]*FileInfo, string, error) {
	// UFile 的 List 需要通过 UCloud API 调用，这里提供一个简化的实现
	// 实际使用时可能需要调用 UCloud API: https://api.ucloud.cn/?Action=GetBucket
	return nil, "", fmt.Errorf("list not implemented for UFile, use UCloud API directly")
}

// Close 关闭存储客户端
func (s *UFileStorage) Close() error {
	// UFile 无需显式关闭
	return nil
}

// buildURL 构建访问 URL
func (s *UFileStorage) buildURL(key string) string {
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.baseURL, "/"), key)
}

// generateAuth 生成 UFile 认证信息
// 简化实现，实际使用可能需要更复杂的签名
func (s *UFileStorage) generateAuth(key string) string {
	// UFile 使用 UCloud 签名机制
	// 格式: UCloud {public_key}:{signature}
	// 这里提供一个简化版本，实际使用请参考 UCloud 文档
	return fmt.Sprintf("UCloud %s:%s", s.publicKey, s.privateKey)
}

// generatePrivateURL 生成私有文件访问 URL
func (s *UFileStorage) generatePrivateURL(key string, expires time.Duration) string {
	// 生成带签名的 URL
	timestamp := time.Now().Add(expires).Unix()
	return fmt.Sprintf("%s/%s?public_key=%s&signature=%s&expires=%d",
		s.endpoint, key, s.publicKey, s.generateSignature(key, timestamp), timestamp)
}

// generateSignature 生成签名
func (s *UFileStorage) generateSignature(key string, timestamp int64) string {
	// 简化实现，实际使用请参考 UCloud 文档
	// UCloud 签名通常需要: method + "\n" + md5 + "\n" + content-type + "\n" + date + "\n" + resource
	return ""
}

// UFileListResponse UFile List API 响应
type UFileListResponse struct {
	RetCode int    `json:"RetCode"`
	Message string `json:"Message"`
	DataSet []struct {
		FileName string `json:"FileName"`
		Size     int64  `json:"Size"`
		ETag     string `json:"ETag"`
	} `json:"DataSet"`
}
