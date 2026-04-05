package service

import (
	"admin_server/internal/handler/pb"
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

// Create 创建菜单
func (s *MenuService) Create(ctx context.Context, req *pb.CreateMenuRequest) (*model.Menu, error) {
	menu := &model.Menu{
		ParentId:   req.GetParentId(),
		MenuName:   req.GetMenuName(),
		MenuType:   int8(req.GetMenuType()),
		SortOrder:  int(req.GetSortOrder()),
		Status:     int8(req.GetStatus()),
		IsHidden:   int8(0),
		IsExternal: int8(0),
		KeepAlive:  int8(0),
	}
	// 可空字段
	if req.GetMenuCode() != "" {
		menu.MenuCode = &req.MenuCode
	}
	if req.GetPath() != "" {
		menu.Path = &req.Path
	}
	if req.GetComponent() != "" {
		menu.Component = &req.Component
	}
	if req.GetIcon() != "" {
		menu.Icon = &req.Icon
	}
	if req.GetPermission() != "" {
		menu.Permission = &req.Permission
	}
	if req.GetExternalLink() != "" {
		menu.ExternalLink = &req.ExternalLink
	}
	if req.GetIsHidden() {
		menu.IsHidden = 1
	}
	if req.GetIsExternal() {
		menu.IsExternal = 1
	}
	if req.GetKeepAlive() {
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
func (s *MenuService) Update(ctx context.Context, req *pb.UpdateMenuRequest) error {
	menu, err := s.menuRepo.GetByID(ctx, req.GetId())
	if err != nil {
		return err
	}

	menu.ParentId = req.GetParentId()
	menu.MenuName = req.GetMenuName()
	menu.MenuType = int8(req.GetMenuType())
	menu.SortOrder = int(req.GetSortOrder())
	menu.Status = int8(req.GetStatus())

	// 可空字段
	if req.GetMenuCode() != "" {
		menu.MenuCode = &req.MenuCode
	}
	if req.GetPath() != "" {
		menu.Path = &req.Path
	}
	if req.GetComponent() != "" {
		menu.Component = &req.Component
	}
	if req.GetIcon() != "" {
		menu.Icon = &req.Icon
	}
	if req.GetPermission() != "" {
		menu.Permission = &req.Permission
	}
	if req.GetExternalLink() != "" {
		menu.ExternalLink = &req.ExternalLink
	}
	menu.IsHidden = 0
	if req.GetIsHidden() {
		menu.IsHidden = 1
	}
	menu.IsExternal = 0
	if req.GetIsExternal() {
		menu.IsExternal = 1
	}
	menu.KeepAlive = 0
	if req.GetKeepAlive() {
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
