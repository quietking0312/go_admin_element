package service

import (
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"fmt"
)

// RoleService 角色业务逻辑层
type RoleService struct {
	roleRepo *repo.RoleRepo
	menuRepo *repo.MenuRepo
}

// NewRoleService 创建角色服务实例
func NewRoleService() *RoleService {
	return &RoleService{
		roleRepo: repo.NewRoleRepo(),
		menuRepo: repo.NewMenuRepo(),
	}
}

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	RoleName    string  `json:"role_name" binding:"required,max=50"`
	RoleCode    string  `json:"role_code" binding:"required,max=50"`
	Description *string `json:"description"`
	Status      int8    `json:"status"`
	SortOrder   int     `json:"sort_order"`
	MenuIDs     []uint64 `json:"menu_ids"`
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	ID          uint64   `json:"id" binding:"required"`
	RoleName    string   `json:"role_name" binding:"required,max=50"`
	RoleCode    string   `json:"role_code" binding:"required,max=50"`
	Description *string  `json:"description"`
	Status      int8     `json:"status"`
	SortOrder   int      `json:"sort_order"`
	MenuIDs     []uint64 `json:"menu_ids"`
}

// Create 创建角色
func (s *RoleService) Create(req *CreateRoleRequest) (*model.Role, error) {
	// 检查角色编码是否已存在
	if _, err := s.roleRepo.GetByCode(req.RoleCode); err == nil {
		return nil, fmt.Errorf("role code already exists")
	}

	role := &model.Role{
		RoleName:    req.RoleName,
		RoleCode:    req.RoleCode,
		Description: req.Description,
		Status:      req.Status,
		SortOrder:   req.SortOrder,
	}

	if role.Status == 0 {
		role.Status = 1 // 默认启用
	}

	if err := s.roleRepo.Create(role); err != nil {
		return nil, err
	}

	// 分配菜单权限
	if len(req.MenuIDs) > 0 {
		if err := s.roleRepo.AssignMenus(role.ID, req.MenuIDs); err != nil {
			return nil, err
		}
	}

	return role, nil
}

// GetByID 根据ID获取角色
func (s *RoleService) GetByID(id uint64) (*model.Role, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 加载菜单权限
	menus, err := s.roleRepo.GetMenus(role.ID)
	if err == nil {
		role.Menus = menus
	}

	return role, nil
}

// Update 更新角色
func (s *RoleService) Update(req *UpdateRoleRequest) error {
	role, err := s.roleRepo.GetByID(req.ID)
	if err != nil {
		return err
	}

	// 如果修改了角色编码，检查是否重复
	if req.RoleCode != role.RoleCode {
		if _, err := s.roleRepo.GetByCode(req.RoleCode); err == nil {
			return fmt.Errorf("role code already exists")
		}
	}

	role.RoleName = req.RoleName
	role.RoleCode = req.RoleCode
	role.Description = req.Description
	role.Status = req.Status
	role.SortOrder = req.SortOrder

	if err := s.roleRepo.Update(role); err != nil {
		return err
	}

	// 更新菜单权限
	if req.MenuIDs != nil {
		if err := s.roleRepo.AssignMenus(role.ID, req.MenuIDs); err != nil {
			return err
		}
	}

	return nil
}

// Delete 删除角色
func (s *RoleService) Delete(id uint64) error {
	return s.roleRepo.Delete(id)
}

// List 获取角色列表
func (s *RoleService) List(page, pageSize int, status *int8) ([]model.Role, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	return s.roleRepo.List(page, pageSize, status)
}

// GetAll 获取所有角色
func (s *RoleService) GetAll() ([]model.Role, error) {
	return s.roleRepo.GetAll()
}

// GetRoleMenus 获取角色的菜单权限
func (s *RoleService) GetRoleMenus(roleID uint64) ([]model.Menu, error) {
	return s.roleRepo.GetMenus(roleID)
}

// AssignMenus 分配菜单权限
func (s *RoleService) AssignMenus(roleID uint64, menuIDs []uint64) error {
	// 检查角色是否存在
	if _, err := s.roleRepo.GetByID(roleID); err != nil {
		return err
	}

	return s.roleRepo.AssignMenus(roleID, menuIDs)
}

// GetRolePermissions 获取角色的权限标识
func (s *RoleService) GetRolePermissions(roleID uint64) ([]string, error) {
	return s.roleRepo.GetPermissions(roleID)
}

// CheckPermission 检查角色是否有某个权限
func (s *RoleService) CheckPermission(roleID uint64, permission string) (bool, error) {
	permissions, err := s.roleRepo.GetPermissions(roleID)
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
