package handler

// 本文件展示如何使用新的统一结构体绑定方式
// 如果要启用，请将本文件内容替换 user_handler.go 的内容

/*

import (
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ========== 请求结构体定义 ==========

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string  `json:"username" binding:"required,min=3,max=50"`
	Password string  `json:"password" binding:"required,min=6,max=100"`
	Nickname *string `json:"nickname"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Phone    *string `json:"phone"`
	RoleID   *uint64 `json:"role_id"`
	Status   int     `json:"status" default:"1"`
}

// GetUserRequest 获取用户请求
type GetUserRequest struct {
	ID uint64 `uri:"id" binding:"required"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	ID       uint64  `uri:"id" binding:"required"`
	Nickname *string `json:"nickname"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Phone    *string `json:"phone"`
	Avatar   *string `json:"avatar"`
	RoleID   *uint64 `json:"role_id"`
	Status   int     `json:"status"`
}

// DeleteUserRequest 删除用户请求
type DeleteUserRequest struct {
	ID uint64 `uri:"id" binding:"required"`
}

// ListUserRequest 用户列表请求
type ListUserRequest struct {
	Page     int    `query:"page" default:"1"`
	PageSize int    `query:"page_size" default:"10"`
	Keyword  string `query:"keyword"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdatePasswordRequest 修改密码请求
type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// UploadAvatarRequest 上传头像请求
type UploadAvatarRequest struct {
	UserID uint64                `form:"user_id" binding:"required"`
	Avatar *multipart.FileHeader `form:"avatar" binding:"required"`
}

// UserHandler 用户处理器
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler() *UserHandler {
	return &UserHandler{
		service: service.NewUserService(),
	}
}

// Create 创建用户
func (h *UserHandler) Create(c *gin.Context) {
	var req CreateUserRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	user, err := h.service.Create(c.Request.Context(), &service.CreateUserRequest{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		RoleId:   req.RoleID,
		Status:   req.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    user,
	})
}

// GetByID 根据ID获取用户
func (h *UserHandler) GetByID(c *gin.Context) {
	var req GetUserRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), req.Id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    user,
	})
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	var req UpdateUserRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	if err := h.service.Update(c.Request.Context(), &service.UpdateUserRequest{
		Id:       req.Id,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
		RoleId:   req.RoleID,
		Status:   req.Status,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
	})
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	var req DeleteUserRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	if err := h.service.Delete(c.Request.Context(), req.Id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}

// List 获取用户列表
func (h *UserHandler) List(c *gin.Context) {
	var req ListUserRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	// 分页参数校验
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	users, total, err := h.service.List(req.Page, req.PageSize, req.Keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      users,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	ip := utils.GetClientIP(c)
	resp, err := h.service.Login(&service.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	}, ip)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登录成功",
		"data":    resp,
	})
}

// GetProfile 获取当前用户信息
func (h *UserHandler) GetProfile(c *gin.Context) {
	// TODO: 从 JWT 中获取用户ID
	userID := uint64(1)

	user, err := h.service.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    user,
	})
}

// UpdatePassword 修改密码
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req UpdatePasswordRequest
	if !utils.MustBindRequest(c, &req) {
		return
	}

	// TODO: 从 JWT 中获取用户ID
	userID := uint64(1)

	if err := h.service.UpdatePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "密码修改成功",
	})
}

// UploadAvatar 上传头像示例
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	var req UploadAvatarRequest
	if !utils.MustBindRequestWithFile(c, &req) {
		return
	}

	// 打开上传的文件
	file, err := req.Avatar.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "文件读取失败",
		})
		return
	}
	defer file.Close()

	// TODO: 处理文件上传，保存到存储服务
	_ = file

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "上传成功",
		"data": gin.H{
			"user_id":  req.UserID,
			"filename": req.Avatar.Filename,
			"size":     req.Avatar.Size,
		},
	})
}

*/
