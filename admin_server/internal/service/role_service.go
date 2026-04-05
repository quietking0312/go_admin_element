package service

import (
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"admin_server/internal/utils"
	"context"
	"fmt"

	"go.uber.org/zap"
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
	RoleName    string   `json:"role_name" binding:"required,max=50"`
	RoleCode    string   `json:"role_code" binding:"required,max=50"`
	Description string   `json:"description"`
	Status      int32    `json:"status"`
	SortOrder   int32    `json:"sort_order"`
	MenuIds     []uint64 `json:"menu_ids"`
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	Id          uint64   `json:"id" binding:"required"`
	RoleName    string   `json:"role_name" binding:"required,max=50"`
	RoleCode    string   `json:"role_code" binding:"required,max=50"`
	Description string   `json:"description"`
	Status      int32    `json:"status"`
	SortOrder   int32    `json:"sort_order"`
	MenuIds     []uint64 `json:"menu_ids"`
}

// Create 创建角色
func (s *RoleService) Create(ctx context.Context, req *CreateRoleRequest) (*model.Role, error) {
	// 检查角色编码是否已存在
	if _, err := s.roleRepo.GetByCode(ctx, req.RoleCode); err == nil {
		utils.WarnContext(ctx, "role code already exists", zap.String("role_code", req.RoleCode))
		return nil, fmt.Errorf("role code already exists")
	}

	role := &model.Role{
		RoleName:  req.RoleName,
		RoleCode:  req.RoleCode,
		Status:    int8(req.Status),
		SortOrder: int(req.SortOrder),
	}
	if req.Description != "" {
		role.Description = &req.Description
	}

	if role.Status == 0 {
		role.Status = 1 // 默认启用
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	// 分配菜单权限
	if len(req.MenuIds) > 0 {
		if err := s.roleRepo.AssignMenus(ctx, role.Id, req.MenuIds); err != nil {
			utils.ErrorContext(ctx, "assign menus failed", zap.Uint64("role_id", role.Id), zap.Error(err))
			return nil, err
		}
	}

	utils.InfoContext(ctx, "role created", zap.Uint64("role_id", role.Id), zap.String("role_code", role.RoleCode))
	return role, nil
}

// GetByID 根据ID获取角色
func (s *RoleService) GetByID(ctx context.Context, id uint64) (*model.Role, error) {
	return s.roleRepo.GetByID(ctx, id)
}

// Update 更新角色
func (s *RoleService) Update(ctx context.Context, req *UpdateRoleRequest) error {
	role, err := s.roleRepo.GetByID(ctx, req.Id)
	if err != nil {
		utils.WarnContext(ctx, "get role for update failed", zap.Uint64("id", req.Id), zap.Error(err))
		return err
	}

	role.RoleName = req.RoleName
	role.RoleCode = req.RoleCode
	role.Status = int8(req.Status)
	role.SortOrder = int(req.SortOrder)
	if req.Description != "" {
		role.Description = &req.Description
	}

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return err
	}

	// 更新菜单权限
	if req.MenuIds != nil {
		if err := s.roleRepo.AssignMenus(ctx, role.Id, req.MenuIds); err != nil {
			utils.ErrorContext(ctx, "assign menus failed", zap.Uint64("role_id", role.Id), zap.Error(err))
			return err
		}
	}

	utils.InfoContext(ctx, "role updated", zap.Uint64("role_id", role.Id))
	return nil
}

// Delete 删除角色
func (s *RoleService) Delete(ctx context.Context, id uint64) error {
	return s.roleRepo.Delete(ctx, id)
}

// List 获取角色列表
func (s *RoleService) List(ctx context.Context, page, pageSize int, status *int32) ([]model.Role, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	var st *int8
	if status != nil {
		sv := int8(*status)
		st = &sv
	}
	return s.roleRepo.List(ctx, page, pageSize, st)
}

// GetAll 获取所有角色
func (s *RoleService) GetAll(ctx context.Context) ([]model.Role, error) {
	return s.roleRepo.GetAll(ctx)
}

// AssignMenus 分配菜单权限
func (s *RoleService) AssignMenus(ctx context.Context, roleId uint64, menuIds []uint64) error {
	// 检查角色是否存在
	if _, err := s.roleRepo.GetByID(ctx, roleId); err != nil {
		return err
	}

	return s.roleRepo.AssignMenus(ctx, roleId, menuIds)
}

// GetMenus 获取角色的菜单列表
func (s *RoleService) GetMenus(ctx context.Context, roleId uint64) ([]model.Menu, error) {
	return s.roleRepo.GetMenus(ctx, roleId)
}

// GetPermissions 获取角色的权限标识
func (s *RoleService) GetPermissions(ctx context.Context, roleId uint64) ([]string, error) {
	return s.roleRepo.GetPermissions(ctx, roleId)
}

// CheckPermission 检查角色是否有指定权限
func (s *RoleService) CheckPermission(ctx context.Context, roleId uint64, permission string) (bool, error) {
	permissions, err := s.roleRepo.GetPermissions(ctx, roleId)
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
