package handler

import (
	"admin_server/internal/define"
	"admin_server/internal/handler/pb"
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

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
	var req pb.CreateUserRequest
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "参数错误")
		return
	}

	user, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		// 根据错误类型返回不同的状态码
		if err.Error() == "username already exists" {
			utils.JSON(c, http.StatusOK, int(pb.ResponseCode_CODE_USER_EXISTS), "用户名已存在")
			return
		}
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", user)
}

// GetByID 根据ID获取用户
func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "用户ID参数错误")
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	utils.SuccessWithMessage(c, "获取成功", user)
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "用户ID参数错误")
		return
	}

	var req pb.UpdateUserRequest
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "请求参数错误")
		return
	}
	req.Id = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功")
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "用户ID参数错误")
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功")
}

// List 获取用户列表
func (h *UserHandler) List(c *gin.Context) {
	// 分页参数
	page := utils.QueryInt(c, "page", 1)
	pageSize := utils.QueryInt(c, "page_size", 10)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 搜索关键词
	keyword := utils.Query(c, "keyword")

	users, total, err := h.service.List(c.Request.Context(), page, pageSize, keyword, nil)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "获取成功", gin.H{
		"list":      users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req pb.LoginRequest
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "用户名或密码不能为空")
		return
	}

	ip := utils.GetClientIP(c)
	resp, err := h.service.Login(c.Request.Context(), &req, ip)
	if err != nil {
		// 登录失败返回 200，但业务码不为 0
		// 这样前端会进入成功拦截器，正确显示错误消息
		utils.JSON(c, http.StatusOK, int(pb.ResponseCode_CODE_UNAUTHORIZED), err.Error())
		return
	}

	utils.SuccessWithMessage(c, "登录成功", resp)
}

// GetProfile 获取当前用户信息
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := uint64(0)
	if uid, exists := c.Get(define.ContextKeyUserID); exists {
		if id, ok := uid.(uint64); ok {
			userID = id
		}
	}

	user, err := h.service.GetByID(c.Request.Context(), userID)
	if err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	utils.SuccessWithMessage(c, "获取成功", user)
}

// UpdatePassword 修改密码
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req pb.UpdatePasswordRequest
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "密码参数错误")
		return
	}

	userID := uint64(0)
	if uid, exists := c.Get(define.ContextKeyUserID); exists {
		if id, ok := uid.(uint64); ok {
			userID = id
		}
	}

	if err := h.service.UpdatePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		utils.JSON(c, http.StatusBadRequest, int(pb.ResponseCode_CODE_ERROR), err.Error())
		return
	}

	utils.SuccessWithMessage(c, "密码修改成功")
}
