package service

import (
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"context"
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
	ParentId     uint64 `json:"parent_id"`
	MenuName     string `json:"menu_name" binding:"required,max=50"`
	MenuCode     string `json:"menu_code"`
	Path         string `json:"path"`
	Component    string `json:"component"`
	Icon         string `json:"icon"`
	MenuType     int32  `json:"menu_type" binding:"required,oneof=1 2 3"`
	Permission   string `json:"permission"`
	SortOrder    int32  `json:"sort_order"`
	Status       int32  `json:"status"`
	IsHidden     bool   `json:"is_hidden"`
	IsExternal   bool   `json:"is_external"`
	ExternalLink string `json:"external_link"`
	KeepAlive    bool   `json:"keep_alive"`
}

// UpdateMenuRequest 更新菜单请求
type UpdateMenuRequest struct {
	Id           uint64 `json:"id" binding:"required"`
	ParentId     uint64 `json:"parent_id"`
	MenuName     string `json:"menu_name" binding:"required,max=50"`
	MenuCode     string `json:"menu_code"`
	Path         string `json:"path"`
	Component    string `json:"component"`
	Icon         string `json:"icon"`
	MenuType     int32  `json:"menu_type" binding:"required,oneof=1 2 3"`
	Permission   string `json:"permission"`
	SortOrder    int32  `json:"sort_order"`
	Status       int32  `json:"status"`
	IsHidden     bool   `json:"is_hidden"`
	IsExternal   bool   `json:"is_external"`
	ExternalLink string `json:"external_link"`
	KeepAlive    bool   `json:"keep_alive"`
}

// Create 创建菜单
func (s *MenuService) Create(ctx context.Context, req *CreateMenuRequest) (*model.Menu, error) {
	menu := &model.Menu{
		ParentId:   req.ParentId,
		MenuName:   req.MenuName,
		MenuType:   int8(req.MenuType),
		SortOrder:  int(req.SortOrder),
		Status:     int8(req.Status),
		IsHidden:   int8(0),
		IsExternal: int8(0),
		KeepAlive:  int8(0),
	}
	// 可空字段
	if req.MenuCode != "" {
		menu.MenuCode = &req.MenuCode
	}
	if req.Path != "" {
		menu.Path = &req.Path
	}
	if req.Component != "" {
		menu.Component = &req.Component
	}
	if req.Icon != "" {
		menu.Icon = &req.Icon
	}
	if req.Permission != "" {
		menu.Permission = &req.Permission
	}
	if req.ExternalLink != "" {
		menu.ExternalLink = &req.ExternalLink
	}
	if req.IsHidden {
		menu.IsHidden = 1
	}
	if req.IsExternal {
		menu.IsExternal = 1
	}
	if req.KeepAlive {
		menu.KeepAlive = 1
	}

	if menu.Status == 0 {
		menu.Status = 1 // 默认启用
	}

	if err := s.menuRepo.Create(ctx, menu); err != nil {
		return nil, err
	}

	return menu, nil
}

// GetByID 根据ID获取菜单
func (s *MenuService) GetByID(ctx context.Context, id uint64) (*model.Menu, error) {
	return s.menuRepo.GetByID(ctx, id)
}

// Update 更新菜单
func (s *MenuService) Update(ctx context.Context, req *UpdateMenuRequest) error {
	menu, err := s.menuRepo.GetByID(ctx, req.Id)
	if err != nil {
		return err
	}

	menu.ParentId = req.ParentId
	menu.MenuName = req.MenuName
	menu.MenuType = int8(req.MenuType)
	menu.SortOrder = int(req.SortOrder)
	menu.Status = int8(req.Status)

	// 可空字段
	if req.MenuCode != "" {
		menu.MenuCode = &req.MenuCode
	}
	if req.Path != "" {
		menu.Path = &req.Path
	}
	if req.Component != "" {
		menu.Component = &req.Component
	}
	if req.Icon != "" {
		menu.Icon = &req.Icon
	}
	if req.Permission != "" {
		menu.Permission = &req.Permission
	}
	if req.ExternalLink != "" {
		menu.ExternalLink = &req.ExternalLink
	}
	menu.IsHidden = 0
	if req.IsHidden {
		menu.IsHidden = 1
	}
	menu.IsExternal = 0
	if req.IsExternal {
		menu.IsExternal = 1
	}
	menu.KeepAlive = 0
	if req.KeepAlive {
		menu.KeepAlive = 1
	}

	return s.menuRepo.Update(ctx, menu)
}

// Delete 删除菜单
func (s *MenuService) Delete(ctx context.Context, id uint64) error {
	return s.menuRepo.Delete(ctx, id)
}

// List 获取菜单列表
func (s *MenuService) List(ctx context.Context, menuType int32, status int32) ([]model.Menu, error) {
	mt := int8(menuType)
	st := int8(status)
	return s.menuRepo.List(ctx, &mt, &st)
}

// GetTree 获取菜单树
func (s *MenuService) GetTree(ctx context.Context) ([]*model.Menu, error) {
	return s.menuRepo.GetTree(ctx)
}

// GetTreeByRoleID 获取角色的菜单树
func (s *MenuService) GetTreeByRoleID(ctx context.Context, roleID uint64) ([]*model.Menu, error) {
	menus, err := s.menuRepo.GetByRoleID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	return buildMenuTree(menus, 0), nil
}

// buildMenuTree 构建菜单树
func buildMenuTree(menus []model.Menu, parentId uint64) []*model.Menu {
	var tree []*model.Menu
	for i := range menus {
		if menus[i].ParentId == parentId {
			menu := menus[i]
			children := buildMenuTree(menus, menu.Id)
			if len(children) > 0 {
				menu.Children = children
			}
			tree = append(tree, &menu)
		}
	}
	return tree
}

// GetUserMenus 获取用户的菜单列表
func (s *MenuService) GetUserMenus(ctx context.Context, roleID uint64) ([]model.Menu, error) {
	return s.menuRepo.GetByRoleID(ctx, roleID)
}

// GetUserMenuTree 获取用户的菜单树
func (s *MenuService) GetUserMenuTree(ctx context.Context, roleID uint64) ([]*model.Menu, error) {
	return s.GetTreeByRoleID(ctx, roleID)
}

// GetUserPermissions 获取用户的权限标识
func (s *MenuService) GetUserPermissions(ctx context.Context, roleID uint64) ([]string, error) {
	return s.menuRepo.GetPermissionsByRoleID(ctx, roleID)
}

// CheckPermission 检查权限
func (s *MenuService) CheckPermission(ctx context.Context, roleID uint64, permission string) (bool, error) {
	permissions, err := s.menuRepo.GetPermissionsByRoleID(ctx, roleID)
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
func (s *MenuService) GetAllPermissions(ctx context.Context) ([]string, error) {
	return s.menuRepo.GetAllPermissions(ctx)
}

// GetMenuTypes 获取菜单类型
func (s *MenuService) GetMenuTypes() []map[string]interface{} {
	return []map[string]interface{}{
		{"value": 1, "label": "目录"},
		{"value": 2, "label": "菜单"},
		{"value": 3, "label": "按钮"},
	}
}
