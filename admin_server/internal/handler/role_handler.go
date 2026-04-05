package handler

import (
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RoleHandler 角色处理器
type RoleHandler struct {
	service *service.RoleService
}

// NewRoleHandler 创建角色处理器
func NewRoleHandler() *RoleHandler {
	return &RoleHandler{
		service: service.NewRoleService(),
	}
}

// Create 创建角色
func (h *RoleHandler) Create(c *gin.Context) {
	var req service.CreateRoleRequest
	if !utils.MustBindJSON(c, &req) {
		return
	}

	role, err := h.service.Create(c.Request.Context(), &req)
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
		"data":    role,
	})
}

// GetByID 根据ID获取角色
func (h *RoleHandler) GetByID(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	role, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "角色不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    role,
	})
}

// Update 更新角色
func (h *RoleHandler) Update(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	var req service.UpdateRoleRequest
	if !utils.MustBindJSON(c, &req) {
		return
	}
	req.Id = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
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

// Delete 删除角色
func (h *RoleHandler) Delete(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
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

// List 获取角色列表
func (h *RoleHandler) List(c *gin.Context) {
	// 分页参数
	page := utils.QueryInt(c, "page", 1)
	pageSize := utils.QueryInt(c, "page_size", 10)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 状态筛选
	var status *int8
	if statusStr := utils.Query(c, "status"); statusStr != "" {
		s, _ := strconv.ParseInt(statusStr, 10, 8)
		s8 := int8(s)
		status = &s8
	}

	var st *int32
	if status != nil {
		sv := int32(*status)
		st = &sv
	}
	roles, total, err := h.service.List(c.Request.Context(), page, pageSize, st)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data": gin.H{
			"list":      roles,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetAll 获取所有角色（下拉选择用）
func (h *RoleHandler) GetAll(c *gin.Context) {
	roles, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    roles,
	})
}

// GetMenus 获取角色的菜单权限
func (h *RoleHandler) GetMenus(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	menus, err := h.service.GetMenus(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    menus,
	})
}

// AssignMenus 分配菜单权限
func (h *RoleHandler) AssignMenus(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	var req struct {
		MenuIDs []uint64 `json:"menu_ids" binding:"required"`
	}
	if !utils.MustBindJSON(c, &req) {
		return
	}

	if err := h.service.AssignMenus(c.Request.Context(), id, req.MenuIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "权限分配成功",
	})
}

// GetPermissions 获取角色的权限标识
func (h *RoleHandler) GetPermissions(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		return
	}

	permissions, err := h.service.GetPermissions(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data":    permissions,
	})
}
