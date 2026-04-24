package handler

import (
	"admin_server/internal/define"
	"admin_server/internal/service"
	"net/http"

	"admin_server/internal/utils"
	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService *service.UserService
	menuService *service.MenuService
	roleService *service.RoleService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		userService: service.NewUserService(),
		menuService: service.NewMenuService(),
		roleService: service.NewRoleService(),
	}
}

// GetUserInfo 获取当前登录用户信息
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	// 从 Session 中获取用户ID
	userID := define.MustSessionFromGin(c).UserID
	if userID == 0 {
		utils.Unauthorized(c, "未登录或登录已过期")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		utils.JSON(c, http.StatusOK, 1001, "获取用户信息失败: "+err.Error())
		return
	}

	// 获取用户角色信息
	roles := []string{}

	// 获取用户权限
	permissions := []string{}
	if user.RoleId > 0 {
		perms, err := h.roleService.GetPermissions(c.Request.Context(), user.RoleId)
		if err == nil {
			permissions = perms
		}
	}

	utils.SuccessWithMessage(c, "获取成功", gin.H{
		"id":          user.Id,
		"username":    user.Username,
		"nickname":    user.Nickname,
		"email":       user.Email,
		"phone":       user.Phone,
		"avatar":      user.Avatar,
		"roles":       roles,
		"permissions": permissions,
	})
}

// GetUserMenus 获取当前登录用户的菜单和权限
func (h *AuthHandler) GetUserMenus(c *gin.Context) {
	// 从 Session 中获取角色ID
	roleID := define.MustSessionFromGin(c).RoleID
	if roleID == 0 {
		// 如果没有角色ID，返回空数据
		utils.SuccessWithMessage(c, "获取成功", gin.H{
			"menus":       []any{},
			"permissions": []string{},
		})
		return
	}

	// 获取菜单树
	menus, err := h.menuService.GetUserMenuTree(c.Request.Context(), roleID)
	if err != nil {
		utils.JSON(c, http.StatusOK, 1001, "获取菜单失败: "+err.Error())
		return
	}

	// 获取权限列表
	permissions, err := h.menuService.GetUserPermissions(c.Request.Context(), roleID)
	if err != nil {
		permissions = []string{}
	}

	utils.SuccessWithMessage(c, "获取成功", gin.H{
		"menus":       menus,
		"permissions": permissions,
	})
}
