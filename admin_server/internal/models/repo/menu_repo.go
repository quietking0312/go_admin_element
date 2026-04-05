package repo

import (
	"admin_server/component/msqlx"
	"admin_server/internal/models/model"
	"context"
	"fmt"
)

// MenuRepo 菜单数据访问层
type MenuRepo struct{}

// NewMenuRepo 创建菜单仓库实例
func NewMenuRepo() *MenuRepo {
	return &MenuRepo{}
}

// Create 创建菜单
func (r *MenuRepo) Create(ctx context.Context, menu *model.Menu) error {
	query := `INSERT INTO menu (parent_id, menu_name, menu_code, path, component, icon, menu_type, permission, 
			  sort_order, status, is_hidden, is_external, external_link, keep_alive, created_at, updated_at) 
			  VALUES (:parent_id, :menu_name, :menu_code, :path, :component, :icon, :menu_type, :permission,
			  :sort_order, :status, :is_hidden, :is_external, :external_link, :keep_alive, NOW(), NOW())`

	result, err := msqlx.NamedExec(query, menu)
	if err != nil {
		return fmt.Errorf("create menu failed: %w", err)
	}

	id, _ := result.LastInsertId()
	menu.Id = uint64(id)
	return nil
}

// GetByID 根据ID获取菜单
func (r *MenuRepo) GetByID(ctx context.Context, id uint64) (*model.Menu, error) {
	query := `SELECT * FROM menu WHERE id = ? AND deleted_at IS NULL`

	var menu model.Menu
	if err := msqlx.Get(&menu, query, id); err != nil {
		return nil, fmt.Errorf("get menu by id failed: %w", err)
	}

	return &menu, nil
}

// Update 更新菜单
func (r *MenuRepo) Update(ctx context.Context, menu *model.Menu) error {
	query := `UPDATE menu SET 
		parent_id = :parent_id,
		menu_name = :menu_name,
		menu_code = :menu_code,
		path = :path,
		component = :component,
		icon = :icon,
		menu_type = :menu_type,
		permission = :permission,
		sort_order = :sort_order,
		status = :status,
		is_hidden = :is_hidden,
		is_external = :is_external,
		external_link = :external_link,
		keep_alive = :keep_alive,
		updated_at = NOW()
	WHERE id = :id AND deleted_at IS NULL`

	_, err := msqlx.NamedExec(query, menu)
	if err != nil {
		return fmt.Errorf("update menu failed: %w", err)
	}

	return nil
}

// Delete 软删除菜单
func (r *MenuRepo) Delete(ctx context.Context, id uint64) error {
	query := `UPDATE menu SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	_, err := msqlx.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete menu failed: %w", err)
	}

	return nil
}

// List 获取菜单列表
func (r *MenuRepo) List(ctx context.Context, menuType *int8, status *int8) ([]model.Menu, error) {
	var args []interface{}
	whereClause := "WHERE deleted_at IS NULL"

	if menuType != nil {
		whereClause += " AND menu_type = ?"
		args = append(args, *menuType)
	}

	if status != nil {
		whereClause += " AND status = ?"
		args = append(args, *status)
	}

	query := fmt.Sprintf(`SELECT * FROM menu %s ORDER BY sort_order ASC, created_at DESC`, whereClause)

	var menus []model.Menu
	if err := msqlx.Select(&menus, query, args...); err != nil {
		return nil, fmt.Errorf("list menus failed: %w", err)
	}

	return menus, nil
}

// GetTree 获取菜单树
func (r *MenuRepo) GetTree(ctx context.Context) ([]*model.Menu, error) {
	query := `SELECT * FROM menu WHERE deleted_at IS NULL AND status = 1 ORDER BY sort_order ASC`

	var menus []model.Menu
	if err := msqlx.Select(&menus, query); err != nil {
		return nil, fmt.Errorf("get menu tree failed: %w", err)
	}

	// 构建树形结构
	tree := buildMenuTree(menus, 0)
	return tree, nil
}

// buildMenuTree 构建菜单树
func buildMenuTree(menus []model.Menu, parentID uint64) []*model.Menu {
	var tree []*model.Menu
	for i := range menus {
		if menus[i].ParentId == parentID {
			// 复制一份，避免修改原始切片
			menu := &menus[i]
			children := buildMenuTree(menus, menu.Id)
			if len(children) > 0 {
				menu.Children = children
			}
			tree = append(tree, menu)
		}
	}
	return tree
}

// GetByRoleID 获取角色的菜单列表
func (r *MenuRepo) GetByRoleID(ctx context.Context, roleID uint64) ([]model.Menu, error) {
	query := `SELECT m.* FROM menu m 
			  INNER JOIN role_menu rm ON m.id = rm.menu_id 
			  WHERE rm.role_id = ? AND m.deleted_at IS NULL AND m.status = 1 
			  ORDER BY m.sort_order ASC`

	var menus []model.Menu
	if err := msqlx.Select(&menus, query, roleID); err != nil {
		return nil, fmt.Errorf("get menus by role id failed: %w", err)
	}

	return menus, nil
}

// GetPermissionsByRoleID 获取角色的权限标识
func (r *MenuRepo) GetPermissionsByRoleID(ctx context.Context, roleID uint64) ([]string, error) {
	query := `SELECT m.permission FROM menu m 
			  INNER JOIN role_menu rm ON m.id = rm.menu_id 
			  WHERE rm.role_id = ? AND m.permission IS NOT NULL AND m.deleted_at IS NULL`

	var permissions []string
	if err := msqlx.Select(&permissions, query, roleID); err != nil {
		return nil, fmt.Errorf("get permissions by role id failed: %w", err)
	}

	return permissions, nil
}

// GetAllPermissions 获取所有权限标识
func (r *MenuRepo) GetAllPermissions(ctx context.Context) ([]string, error) {
	query := `SELECT permission FROM menu WHERE permission IS NOT NULL AND deleted_at IS NULL`

	var permissions []string
	if err := msqlx.Select(&permissions, query); err != nil {
		return nil, fmt.Errorf("get all permissions failed: %w", err)
	}

	return permissions, nil
}

// CheckPermissionExists 检查权限标识是否存在
func (r *MenuRepo) CheckPermissionExists(ctx context.Context, permission string) (bool, error) {
	query := `SELECT COUNT(*) FROM menu WHERE permission = ? AND deleted_at IS NULL`

	var count int64
	if err := msqlx.Get(&count, query, permission); err != nil {
		return false, fmt.Errorf("check permission exists failed: %w", err)
	}

	return count > 0, nil
}
