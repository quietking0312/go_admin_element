package service

import (
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
)

// MenuService 菜单业务逻辑层
type MenuService struct {
	menuRepo *repo.MenuRepo
}

// NewMenuService 创建菜单服务实例
func NewMenuService() *MenuService {
	return &MenuService{
		menuRepo: repo.NewMenuRepo(),
	}
}

// CreateMenuRequest 创建菜单请求
type CreateMenuRequest struct {
	ParentID     uint64  `json:"parent_id"`
	MenuName     string  `json:"menu_name" binding:"required,max=50"`
	MenuCode     *string `json:"menu_code"`
	Path         *string `json:"path"`
	Component    *string `json:"component"`
	Icon         *string `json:"icon"`
	MenuType     int8    `json:"menu_type" binding:"required,oneof=1 2 3"`
	Permission   *string `json:"permission"`
	SortOrder    int     `json:"sort_order"`
	Status       int8    `json:"status"`
	IsHidden     int8    `json:"is_hidden"`
	IsExternal   int8    `json:"is_external"`
	ExternalLink *string `json:"external_link"`
	KeepAlive    int8    `json:"keep_alive"`
}

// UpdateMenuRequest 更新菜单请求
type UpdateMenuRequest struct {
	ID           uint64  `json:"id" binding:"required"`
	ParentID     uint64  `json:"parent_id"`
	MenuName     string  `json:"menu_name" binding:"required,max=50"`
	MenuCode     *string `json:"menu_code"`
	Path         *string `json:"path"`
	Component    *string `json:"component"`
	Icon         *string `json:"icon"`
	MenuType     int8    `json:"menu_type" binding:"required,oneof=1 2 3"`
	Permission   *string `json:"permission"`
	SortOrder    int     `json:"sort_order"`
	Status       int8    `json:"status"`
	IsHidden     int8    `json:"is_hidden"`
	IsExternal   int8    `json:"is_external"`
	ExternalLink *string `json:"external_link"`
	KeepAlive    int8    `json:"keep_alive"`
}

// Create 创建菜单
func (s *MenuService) Create(req *CreateMenuRequest) (*model.Menu, error) {
	menu := &model.Menu{
		ParentID:     req.ParentID,
		MenuName:     req.MenuName,
		MenuCode:     req.MenuCode,
		Path:         req.Path,
		Component:    req.Component,
		Icon:         req.Icon,
		MenuType:     req.MenuType,
		Permission:   req.Permission,
		SortOrder:    req.SortOrder,
		Status:       req.Status,
		IsHidden:     req.IsHidden,
		IsExternal:   req.IsExternal,
		ExternalLink: req.ExternalLink,
		KeepAlive:    req.KeepAlive,
	}

	if menu.Status == 0 {
		menu.Status = 1 // 默认启用
	}

	if err := s.menuRepo.Create(menu); err != nil {
		return nil, err
	}

	return menu, nil
}

// GetByID 根据ID获取菜单
func (s *MenuService) GetByID(id uint64) (*model.Menu, error) {
	return s.menuRepo.GetByID(id)
}

// Update 更新菜单
func (s *MenuService) Update(req *UpdateMenuRequest) error {
	menu, err := s.menuRepo.GetByID(req.ID)
	if err != nil {
		return err
	}

	menu.ParentID = req.ParentID
	menu.MenuName = req.MenuName
	menu.MenuCode = req.MenuCode
	menu.Path = req.Path
	menu.Component = req.Component
	menu.Icon = req.Icon
	menu.MenuType = req.MenuType
	menu.Permission = req.Permission
	menu.SortOrder = req.SortOrder
	menu.Status = req.Status
	menu.IsHidden = req.IsHidden
	menu.IsExternal = req.IsExternal
	menu.ExternalLink = req.ExternalLink
	menu.KeepAlive = req.KeepAlive

	return s.menuRepo.Update(menu)
}

// Delete 删除菜单
func (s *MenuService) Delete(id uint64) error {
	return s.menuRepo.Delete(id)
}

// List 获取菜单列表
func (s *MenuService) List(menuType *int8, status *int8) ([]model.Menu, error) {
	return s.menuRepo.List(menuType, status)
}

// GetTree 获取菜单树
func (s *MenuService) GetTree() ([]model.Menu, error) {
	return s.menuRepo.GetTree()
}

// GetTreeByRoleID 获取角色的菜单树
func (s *MenuService) GetTreeByRoleID(roleID uint64) ([]model.Menu, error) {
	menus, err := s.menuRepo.GetByRoleID(roleID)
	if err != nil {
		return nil, err
	}

	return buildMenuTree(menus, 0), nil
}

// buildMenuTree 构建菜单树
func buildMenuTree(menus []model.Menu, parentID uint64) []model.Menu {
	var tree []model.Menu
	for _, menu := range menus {
		if menu.ParentID == parentID {
			children := buildMenuTree(menus, menu.ID)
			if len(children) > 0 {
				menu.Children = children
			}
			tree = append(tree, menu)
		}
	}
	return tree
}

// GetUserMenus 获取用户的菜单列表
func (s *MenuService) GetUserMenus(roleID uint64) ([]model.Menu, error) {
	return s.menuRepo.GetByRoleID(roleID)
}

// GetUserMenuTree 获取用户的菜单树
func (s *MenuService) GetUserMenuTree(roleID uint64) ([]model.Menu, error) {
	return s.GetTreeByRoleID(roleID)
}

// GetUserPermissions 获取用户的权限标识
func (s *MenuService) GetUserPermissions(roleID uint64) ([]string, error) {
	return s.menuRepo.GetPermissionsByRoleID(roleID)
}

// CheckPermission 检查权限
func (s *MenuService) CheckPermission(roleID uint64, permission string) (bool, error) {
	permissions, err := s.menuRepo.GetPermissionsByRoleID(roleID)
	if err != nil {
		return false, err
	}

	for _, p := range permissions {
		if p == permission {
			return true, nil
		}
	}

	return false, nil
}

// GetAllPermissions 获取所有权限标识
func (s *MenuService) GetAllPermissions() ([]string, error) {
	return s.menuRepo.GetAllPermissions()
}

// GetMenuTypes 获取菜单类型
func (s *MenuService) GetMenuTypes() []map[string]interface{} {
	return []map[string]interface{}{
		{"value": model.MenuTypeDirectory, "label": "目录"},
		{"value": model.MenuTypeMenu, "label": "菜单"},
		{"value": model.MenuTypeButton, "label": "按钮"},
	}
}
