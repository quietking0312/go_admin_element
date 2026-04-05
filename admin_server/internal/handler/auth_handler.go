package handler

import (
	"admin_server/internal/middleware"
	"admin_server/internal/service"
	"net/http"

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
	// 从 JWT 上下文中获取用户ID
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录或登录已过期",
		})
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "获取用户信息失败: " + err.Error(),
		})
		return
	}

	// 获取用户角色信息
	roles := []string{}

	// 获取用户权限
	permissions := []string{}
	if user.RoleId != nil && *user.RoleId > 0 {
		perms, err := h.roleService.GetPermissions(c.Request.Context(), *user.RoleId)
		if err == nil {
			permissions = perms
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data": gin.H{
			"id":          user.Id,
			"username":    user.Username,
			"nickname":    user.Nickname,
			"email":       user.Email,
			"phone":       user.Phone,
			"avatar":      user.Avatar,
			"roles":       roles,
			"permissions": permissions,
		},
	})
}

// GetUserMenus 获取当前登录用户的菜单和权限
func (h *AuthHandler) GetUserMenus(c *gin.Context) {
	// 从 JWT 上下文中获取角色ID
	roleID := middleware.GetRoleID(c)
	if roleID == 0 {
		// 如果没有角色ID，返回空数据
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "获取成功",
			"data": gin.H{
				"menus":       []any{},
				"permissions": []string{},
			},
		})
		return
	}

	// 获取菜单树
	menus, err := h.menuService.GetUserMenuTree(c.Request.Context(), roleID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "获取菜单失败: " + err.Error(),
		})
		return
	}

	// 获取权限列表
	permissions, err := h.menuService.GetUserPermissions(c.Request.Context(), roleID)
	if err != nil {
		permissions = []string{}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取成功",
		"data": gin.H{
			"menus":       menus,
			"permissions": permissions,
		},
	})
}
