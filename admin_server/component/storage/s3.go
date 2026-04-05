package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Storage AWS S3 存储
type S3Storage struct {
	client *s3.Client
	config *Config
}

// NewS3Storage 创建 AWS S3 存储客户端
func NewS3Storage(cfg *Config) (*S3Storage, error) {
	if err := cfg.ValidateConfig(); err != nil {
		return nil, err
	}

	// 构建 AWS 配置
	awsCfg := &aws.Config{
		Region: cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			cfg.Token,
		),
	}

	// 如果指定了自定义端点（兼容其他 S3 兼容服务）
	if cfg.Endpoint != "" {
		awsCfg.EndpointResolverWithOptions = aws.EndpointResolverWithOptionsFunc(
			func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{
					URL:               cfg.Endpoint,
					HostnameImmutable: true,
					Source:            aws.EndpointSourceCustom,
				}, nil
			},
		)
	}

	// 创建 S3 客户端
	client := s3.NewFromConfig(*awsCfg)

	return &S3Storage{
		client: client,
		config: cfg,
	}, nil
}

// Upload 上传文件到 S3
func (s *S3Storage) Upload(ctx context.Context, reader io.Reader, opts *UploadOptions) (*FileInfo, error) {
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

	// 构建输入
	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.config.Bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	}

	// 设置 ACL
	if opts.ACL != "" {
		// S3 ACL: private, public-read, public-read-write, authenticated-read, etc.
		input.ACL = types.ObjectCannedACL(opts.ACL)
	}

	// 设置元数据
	if len(opts.Metadata) > 0 {
		input.Metadata = opts.Metadata
	}

	// 上传
	result, err := s.client.PutObject(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	info := &FileInfo{
		Key:         key,
		URL:         s.buildURL(key),
		Size:        int64(len(data)),
		ContentType: contentType,
		ETag:        aws.ToString(result.ETag),
	}

	return info, nil
}

// UploadBytes 上传字节数组
func (s *S3Storage) UploadBytes(ctx context.Context, data []byte, opts *UploadOptions) (*FileInfo, error) {
	return s.Upload(ctx, bytes.NewReader(data), opts)
}

// UploadFile 上传本地文件
func (s *S3Storage) UploadFile(ctx context.Context, filepath string, opts *UploadOptions) (*FileInfo, error) {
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
func (s *S3Storage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// 检查是否是 404
		var nsk *types.NoSuchKey
		if ok := errors.As(err, &nsk); ok {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}
	return result.Body, nil
}

// Delete 删除文件
func (s *S3Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteFailed, err)
	}
	return nil
}

// GetURL 获取文件访问 URL
func (s *S3Storage) GetURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if s.config.Private && expires > 0 {
		// 生成预签名 URL
		presignClient := s3.NewPresignClient(s.client)
		result, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(s.config.Bucket),
			Key:    aws.String(key),
		}, s3.WithPresignExpires(expires))
		if err != nil {
			return "", fmt.Errorf("failed to generate presigned url: %w", err)
		}
		return result.URL, nil
	}

	return s.buildURL(key), nil
}

// Exists 检查文件是否存在
func (s *S3Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// 检查是否是 404
		var nsk *types.NotFound
		if ok := errors.As(err, &nsk); ok {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetInfo 获取文件信息
func (s *S3Storage) GetInfo(ctx context.Context, key string) (*FileInfo, error) {
	result, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// 检查是否是 404
		var nsk *types.NotFound
		if ok := errors.As(err, &nsk); ok {
			return nil, ErrFileNotFound
		}
		return nil, err
	}

	info := &FileInfo{
		Key:          key,
		URL:          s.buildURL(key),
		Size:         aws.ToInt64(result.ContentLength),
		ContentType:  aws.ToString(result.ContentType),
		ETag:         aws.ToString(result.ETag),
		LastModified: aws.ToTime(result.LastModified),
	}

	return info, nil
}

// List 列出文件列表
func (s *S3Storage) List(ctx context.Context, prefix, marker string, limit int) ([]*FileInfo, string, error) {
	if limit <= 0 {
		limit = 100
	}

	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(s.config.Bucket),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int32(int32(limit)),
	}

	// 使用 StartAfter 代替 Marker（S3 API v2）
	if marker != "" {
		input.StartAfter = aws.String(marker)
	}

	result, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		return nil, "", err
	}

	var files []*FileInfo
	for _, obj := range result.Contents {
		files = append(files, &FileInfo{
			Key:          aws.ToString(obj.Key),
			URL:          s.buildURL(aws.ToString(obj.Key)),
			Size:         aws.ToInt64(obj.Size),
			ETag:         aws.ToString(obj.ETag),
			LastModified: aws.ToTime(obj.LastModified),
		})
	}

	nextMarker := ""
	if result.IsTruncated != nil && *result.IsTruncated {
		if result.Contents != nil && len(result.Contents) > 0 {
			nextMarker = aws.ToString(result.Contents[len(result.Contents)-1].Key)
		}
	}

	return files, nextMarker, nil
}

// Close 关闭存储客户端
func (s *S3Storage) Close() error {
	// S3 客户端无需显式关闭
	return nil
}

// buildURL 构建访问 URL
func (s *S3Storage) buildURL(key string) string {
	if s.config.BaseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.config.BaseURL, "/"), key)
	}
	// 默认 S3 URL 格式
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.config.Bucket, s.config.Region, key)
}
