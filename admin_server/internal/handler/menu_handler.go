package handler

import (
	"admin_server/internal/define"
	"admin_server/internal/handler/pb"
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MenuHandler 菜单处理器
type MenuHandler struct {
	service *service.MenuService
}

// NewMenuHandler 创建菜单处理器
func NewMenuHandler() *MenuHandler {
	return &MenuHandler{
		service: service.NewMenuService(),
	}
}

// Create 创建菜单
func (h *MenuHandler) Create(c *gin.Context) {
	var req pb.CreateMenuRequest
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "请求参数错误")
		return
	}

	menu, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", menu)
}

// GetByID 根据ID获取菜单
func (h *MenuHandler) GetByID(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "菜单ID参数错误")
		return
	}

	menu, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "菜单不存在")
		return
	}

	utils.SuccessWithMessage(c, "获取成功", menu)
}

// Update 更新菜单
func (h *MenuHandler) Update(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "菜单ID参数错误")
		return
	}

	var req pb.UpdateMenuRequest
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

// Delete 删除菜单
func (h *MenuHandler) Delete(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		utils.BadRequest(c, "菜单ID参数错误")
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功")
}

// List 获取菜单列表
func (h *MenuHandler) List(c *gin.Context) {
	// 类型筛选
	var menuType *int8
	if typeStr := utils.Query(c, "menu_type"); typeStr != "" {
		t, _ := strconv.ParseInt(typeStr, 10, 8)
		t8 := int8(t)
		menuType = &t8
	}

	// 状态筛选
	var status *int8
	if statusStr := utils.Query(c, "status"); statusStr != "" {
		s, _ := strconv.ParseInt(statusStr, 10, 8)
		s8 := int8(s)
		status = &s8
	}

	var mt, st int32
	if menuType != nil {
		mt = int32(*menuType)
	}
	if status != nil {
		st = int32(*status)
	}
	menus, err := h.service.List(c.Request.Context(), mt, st)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "获取成功", menus)
}

// GetTree 获取菜单树
func (h *MenuHandler) GetTree(c *gin.Context) {
	menus, err := h.service.GetTree(c.Request.Context())
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "获取成功", menus)
}

// GetUserMenus 获取当前用户的菜单
func (h *MenuHandler) GetUserMenus(c *gin.Context) {
	roleID := uint64(0)
	if rid, exists := c.Get(define.ContextKeyRoleID); exists {
		if id, ok := rid.(uint64); ok {
			roleID = id
		}
	}
	menus, err := h.service.GetUserMenuTree(c.Request.Context(), roleID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "获取成功", menus)
}

// GetUserPermissions 获取当前用户的权限
func (h *MenuHandler) GetUserPermissions(c *gin.Context) {
	roleID := uint64(0)
	if rid, exists := c.Get(define.ContextKeyRoleID); exists {
		if id, ok := rid.(uint64); ok {
			roleID = id
		}
	}
	permissions, err := h.service.GetUserPermissions(c.Request.Context(), roleID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "获取成功", permissions)
}

// GetMenuTypes 获取菜单类型
func (h *MenuHandler) GetMenuTypes(c *gin.Context) {
	types := h.service.GetMenuTypes()
	utils.SuccessWithMessage(c, "获取成功", types)
}

// CheckPermission 检查权限
func (h *MenuHandler) CheckPermission(c *gin.Context) {
	var req struct {
		Permission string `json:"permission" binding:"required"`
	}
	if !utils.MustBindJSON(c, &req) {
		utils.BadRequest(c, "权限参数错误")
		return
	}

	roleID := uint64(0)
	if rid, exists := c.Get(define.ContextKeyRoleID); exists {
		if id, ok := rid.(uint64); ok {
			roleID = id
		}
	}

	has, err := h.service.CheckPermission(c.Request.Context(), roleID, req.Permission)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "检查成功", gin.H{
		"has_permission": has,
	})
}
