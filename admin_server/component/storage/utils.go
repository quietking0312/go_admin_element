package storage

import (
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GenerateKey 生成文件存储路径
// 格式: prefix/yyyy/mm/dd/uuid.ext
func GenerateKey(prefix, filename string) string {
	now := time.Now()
	uuid := uuid.New().String()
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".bin"
	}

	var parts []string
	if prefix != "" {
		parts = append(parts, strings.Trim(prefix, "/"))
	}
	parts = append(parts,
		fmt.Sprintf("%04d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
		uuid+ext,
	)

	return strings.Join(parts, "/")
}

// GetContentType 根据文件名获取 MIME 类型
func GetContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return "application/octet-stream"
	}

	// 移除扩展名前的点
	if ext[0] == '.' {
		ext = ext[1:]
	}

	// 特殊处理一些常见类型
	switch ext {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "svg":
		return "image/svg+xml"
	case "pdf":
		return "application/pdf"
	case "doc":
		return "application/msword"
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "xls":
		return "application/vnd.ms-excel"
	case "xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case "ppt":
		return "application/vnd.ms-powerpoint"
	case "pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case "txt":
		return "text/plain"
	case "html", "htm":
		return "text/html"
	case "css":
		return "text/css"
	case "js":
		return "application/javascript"
	case "json":
		return "application/json"
	case "xml":
		return "application/xml"
	case "zip":
		return "application/zip"
	case "rar":
		return "application/x-rar-compressed"
	case "7z":
		return "application/x-7z-compressed"
	case "mp3":
		return "audio/mpeg"
	case "mp4":
		return "video/mp4"
	case "webm":
		return "video/webm"
	case "ogg":
		return "audio/ogg"
	case "wav":
		return "audio/wav"
	case "avi":
		return "video/x-msvideo"
	case "mov":
		return "video/quicktime"
	case "wmv":
		return "video/x-ms-wmv"
	case "flv":
		return "video/x-flv"
	case "mkv":
		return "video/x-matroska"
	case "ts":
		return "video/mp2t"
	case "m3u8":
		return "application/vnd.apple.mpegurl"
	case "apk":
		return "application/vnd.android.package-archive"
	case "ipa":
		return "application/octet-stream" // iOS 应用没有标准 MIME 类型
	case "exe":
		return "application/x-msdownload"
	case "dmg":
		return "application/x-apple-diskimage"
	case "iso":
		return "application/x-iso9660-image"
	}

	// 使用标准库检测
	contentType := mime.TypeByExtension("." + ext)
	if contentType != "" {
		return contentType
	}

	return "application/octet-stream"
}

// IsImage 检查是否为图片文件
func IsImage(filename string) bool {
	contentType := GetContentType(filename)
	return strings.HasPrefix(contentType, "image/")
}

// IsVideo 检查是否为视频文件
func IsVideo(filename string) bool {
	contentType := GetContentType(filename)
	return strings.HasPrefix(contentType, "video/")
}

// IsAudio 检查是否为音频文件
func IsAudio(filename string) bool {
	contentType := GetContentType(filename)
	return strings.HasPrefix(contentType, "audio/")
}

// IsDocument 检查是否为文档文件
func IsDocument(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	docExts := []string{".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".pdf", ".txt", ".rtf", ".odt", ".ods", ".odp"}
	for _, docExt := range docExts {
		if ext == docExt {
			return true
		}
	}
	return false
}

// FormatSize 格式化文件大小
func FormatSize(size int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.2f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// SanitizeFilename 清理文件名（移除非法字符）
func SanitizeFilename(filename string) string {
	// 移除路径分隔符和非法字符
	illegal := []string{"/", "\\", "<", ">", ":", "\"", "|", "?", "*"}
	result := filename
	for _, char := range illegal {
		result = strings.ReplaceAll(result, char, "_")
	}
	return result
}
