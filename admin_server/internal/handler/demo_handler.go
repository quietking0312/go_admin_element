package handler

import (
	"fmt"
	"github.com/quietking0312/component/mexcel"
	"path/filepath"
	"strconv"
	"time"

	"admin_server/internal/utils"
	"github.com/gin-gonic/gin"
)

// DemoItem Demo 数据项
type DemoItem struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Status     int    `json:"status"`
	CreateTime string `json:"createTime"`
}

// DemoFile 上传的文件信息
type DemoFile struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Size        int64  `json:"size"`
	UploadTime  string `json:"uploadTime"`
}

// DemoHandler Demo 处理器
type DemoHandler struct {
	// 内存存储，不写入数据库
	items []DemoItem
	files []DemoFile
}

// NewDemoHandler 创建 Demo 处理器
func NewDemoHandler() *DemoHandler {
	// 初始化一些 mock 数据
	items := make([]DemoItem, 100)
	for i := 0; i < 100; i++ {
		items[i] = DemoItem{
			ID:         i + 1,
			Name:       fmt.Sprintf("用户%d", i+1),
			Email:      fmt.Sprintf("user%d@example.com", i+1),
			Phone:      fmt.Sprintf("138%08d", i+1),
			Status:     (i % 2),
			CreateTime: time.Now().Add(-time.Duration(i) * time.Hour * 24).Format("2006-01-02 15:04:05"),
		}
	}

	return &DemoHandler{
		items: items,
		files: make([]DemoFile, 0),
	}
}

// List 获取列表
func (h *DemoHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	keyword := c.Query("keyword")
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 筛选数据
	filtered := make([]DemoItem, 0)
	for _, item := range h.items {
		// 关键词筛选
		if keyword != "" {
			if !(contains(item.Name, keyword) || contains(item.Email, keyword) || contains(item.Phone, keyword)) {
				continue
			}
		}

		// 状态筛选
		if status != "" {
			statusInt, _ := strconv.Atoi(status)
			if item.Status != statusInt {
				continue
			}
		}

		filtered = append(filtered, item)
	}

	// 分页
	total := len(filtered)
	start := (page - 1) * pageSize
	end := start + pageSize

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	list := make([]DemoItem, 0)
	if start < total {
		list = filtered[start:end]
	}

	utils.SuccessWithMessage(c, "success", gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	},
	)
}

// Upload 文件上传
func (h *DemoHandler) Upload(c *gin.Context) {
	name := c.PostForm("name")
	fileType := c.PostForm("type")
	description := c.PostForm("description")

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "获取文件失败: "+err.Error())
		return
	}

	// 验证文件类型
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true,
		".gif": true, ".pdf": true,
		".doc": true, ".docx": true,
		".xls": true, ".xlsx": true,
		".mp4": true, ".avi": true,
	}
	if !allowedExts[ext] {
		utils.BadRequest(c, "不支持的文件类型: "+ext)
		return
	}

	// 验证文件大小 (10MB)
	if file.Size > 10*1024*1024 {
		utils.BadRequest(c, "文件大小超过限制 (最大10MB)")
		return
	}

	// 保存到内存（实际项目中应该保存到 OSS 或本地目录）
	// 这里只是模拟保存
	fileRecord := DemoFile{
		Name:        name,
		Type:        fileType,
		Description: description,
		URL:         fmt.Sprintf("/uploads/%s_%d%s", file.Filename, time.Now().Unix(), ext),
		Size:        file.Size,
		UploadTime:  time.Now().Format("2006-01-02 15:04:05"),
	}
	h.files = append(h.files, fileRecord)

	utils.SuccessWithMessage(c, "上传成功", gin.H{
		"url":  fileRecord.URL,
		"name": file.Filename,
		"size": file.Size,
	},
	)
}

// Update 更新数据
func (h *DemoHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID 格式错误")
		return
	}

	var req struct {
		Name   string `json:"name"`
		Email  string `json:"email"`
		Phone  string `json:"phone"`
		Status int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查找并更新
	found := false
	for i := range h.items {
		if h.items[i].ID == id {
			h.items[i].Name = req.Name
			h.items[i].Email = req.Email
			h.items[i].Phone = req.Phone
			h.items[i].Status = req.Status
			found = true
			break
		}
	}

	if !found {
		utils.NotFound(c, "数据不存在")
		return
	}

	utils.SuccessWithMessage(c, "更新成功")
}

// Delete 删除数据
func (h *DemoHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID 格式错误")
		return
	}

	// 查找并删除
	found := false
	for i, item := range h.items {
		if item.ID == id {
			// 从切片中删除
			h.items = append(h.items[:i], h.items[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		utils.NotFound(c, "数据不存在")
		return
	}

	utils.SuccessWithMessage(c, "删除成功")
}

// GetFiles 获取上传的文件列表（扩展接口）
func (h *DemoHandler) GetFiles(c *gin.Context) {
	utils.SuccessWithMessage(c, "success", h.files)
}

// ExportExcel 导出 Excel
func (h *DemoHandler) ExportExcel(c *gin.Context) {
	keyword := c.Query("keyword")
	status := c.Query("status")

	// 筛选数据（与 List 保持一致的筛选逻辑）
	filtered := make([]DemoItem, 0)
	for _, item := range h.items {
		if keyword != "" {
			if !(contains(item.Name, keyword) || contains(item.Email, keyword) || contains(item.Phone, keyword)) {
				continue
			}
		}
		if status != "" {
			statusInt, _ := strconv.Atoi(status)
			if item.Status != statusInt {
				continue
			}
		}
		filtered = append(filtered, item)
	}

	// 创建 Excel 写入器
	w := mexcel.NewWriter(mexcel.WithSheetName("Demo数据"))
	defer w.Close()

	// 写入表头
	if err := w.WriteHeader("ID", "名称", "邮箱", "电话", "状态", "创建时间"); err != nil {
		utils.InternalServerError(c, "导出失败: "+err.Error())
		return
	}

	// 写入数据行
	for _, item := range filtered {
		statusText := "禁用"
		if item.Status == 1 {
			statusText = "启用"
		}
		if err := w.WriteRow(
			item.ID,
			item.Name,
			item.Email,
			item.Phone,
			statusText,
			item.CreateTime,
		); err != nil {
			utils.InternalServerError(c, "导出失败: "+err.Error())
			return
		}
	}

	// 生成文件名
	filename := fmt.Sprintf("demo_data_%s.xlsx", time.Now().Format("20060102_150405"))

	// 写入响应
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	if _, err := w.WriteTo(c.Writer); err != nil {
		utils.InternalServerError(c, "导出失败: "+err.Error())
		return
	}
}

// 字符串包含检查
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
