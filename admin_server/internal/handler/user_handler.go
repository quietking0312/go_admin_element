package handler

import (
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
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "参数错误",
		})
		return
	}

	user, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		// 根据错误类型返回不同的状态码
		if err.Error() == "username already exists" {
			c.JSON(http.StatusOK, gin.H{
				"code":    pb.ResponseCode_CODE_USER_EXISTS,
				"message": "用户名已存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "创建成功",
		"data":    user,
	})
}

// GetByID 根据ID获取用户
func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "用户ID参数错误",
		})
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    pb.ResponseCode_CODE_NOT_FOUND,
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    user,
	})
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "用户ID参数错误",
		})
		return
	}

	var req pb.UpdateUserRequest
	if !utils.MustBindJSON(c, &req) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "请求参数错误",
		})
		return
	}
	req.Id = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "更新成功",
	})
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "用户ID参数错误",
		})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "删除成功",
	})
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
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data": gin.H{
			"list":      users,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req pb.LoginRequest
	if !utils.MustBindJSON(c, &req) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "用户名或密码不能为空",
		})
		return
	}

	ip := utils.GetClientIP(c)
	resp, err := h.service.Login(c.Request.Context(), &req, ip)
	if err != nil {
		// 登录失败返回 200，但业务码不为 0
		// 这样前端会进入成功拦截器，正确显示错误消息
		c.JSON(http.StatusOK, gin.H{
			"code":    pb.ResponseCode_CODE_UNAUTHORIZED,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "登录成功",
		"data":    resp,
	})
}

// GetProfile 获取当前用户信息
func (h *UserHandler) GetProfile(c *gin.Context) {
	// TODO: 从 JWT 中获取用户ID
	userID := uint64(1)

	user, err := h.service.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    pb.ResponseCode_CODE_NOT_FOUND,
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    user,
	})
}

// UpdatePassword 修改密码
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if !utils.MustBindJSON(c, &req) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "密码参数错误",
		})
		return
	}

	// TODO: 从 JWT 中获取用户ID
	userID := uint64(1)

	if err := h.service.UpdatePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "密码修改成功",
	})
}
