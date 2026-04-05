package repo

import (
	"admin_server/component/msqlx"
	"admin_server/internal/models/model"
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// RoleRepo 角色数据访问层
type RoleRepo struct{}

// NewRoleRepo 创建角色仓库实例
func NewRoleRepo() *RoleRepo {
	return &RoleRepo{}
}

// Create 创建角色
func (r *RoleRepo) Create(ctx context.Context, role *model.Role) error {
	query := `INSERT INTO role (role_name, role_code, description, status, sort_order, created_at, updated_at) 
			  VALUES (:role_name, :role_code, :description, :status, :sort_order, NOW(), NOW())`

	result, err := msqlx.NamedExec(query, role)
	if err != nil {
		return fmt.Errorf("create role failed: %w", err)
	}

	id, _ := result.LastInsertId()
	role.Id = uint64(id)
	return nil
}

// GetByID 根据ID获取角色
func (r *RoleRepo) GetByID(ctx context.Context, id uint64) (*model.Role, error) {
	query := `SELECT * FROM role WHERE id = ? AND deleted_at IS NULL`

	var role model.Role
	if err := msqlx.Get(&role, query, id); err != nil {
		return nil, fmt.Errorf("get role by id failed: %w", err)
	}

	return &role, nil
}

// GetByCode 根据编码获取角色
func (r *RoleRepo) GetByCode(ctx context.Context, code string) (*model.Role, error) {
	query := `SELECT * FROM role WHERE role_code = ? AND deleted_at IS NULL`

	var role model.Role
	if err := msqlx.Get(&role, query, code); err != nil {
		return nil, fmt.Errorf("get role by code failed: %w", err)
	}

	return &role, nil
}

// Update 更新角色
func (r *RoleRepo) Update(ctx context.Context, role *model.Role) error {
	query := `UPDATE role SET 
		role_name = :role_name,
		role_code = :role_code,
		description = :description,
		status = :status,
		sort_order = :sort_order,
		updated_at = NOW()
	WHERE id = :id AND deleted_at IS NULL`

	_, err := msqlx.NamedExec(query, role)
	if err != nil {
		return fmt.Errorf("update role failed: %w", err)
	}

	return nil
}

// Delete 软删除角色
func (r *RoleRepo) Delete(ctx context.Context, id uint64) error {
	query := `UPDATE role SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	_, err := msqlx.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete role failed: %w", err)
	}

	return nil
}

// List 获取角色列表
func (r *RoleRepo) List(ctx context.Context, page, pageSize int, status *int8) ([]model.Role, int64, error) {
	var args []interface{}
	whereClause := "WHERE deleted_at IS NULL"

	if status != nil {
		whereClause += " AND status = ?"
		args = append(args, *status)
	}

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM role " + whereClause
	var total int64
	if err := msqlx.Get(&total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count roles failed: %w", err)
	}

	// 获取列表
	query := fmt.Sprintf(`SELECT * FROM role %s ORDER BY sort_order ASC, created_at DESC LIMIT ? OFFSET ?`, whereClause)
	args = append(args, pageSize, (page-1)*pageSize)

	var roles []model.Role
	if err := msqlx.Select(&roles, query, args...); err != nil {
		return nil, 0, fmt.Errorf("list roles failed: %w", err)
	}

	return roles, total, nil
}

// GetAll 获取所有角色
func (r *RoleRepo) GetAll(ctx context.Context) ([]model.Role, error) {
	query := `SELECT * FROM role WHERE deleted_at IS NULL AND status = 1 ORDER BY sort_order ASC`

	var roles []model.Role
	if err := msqlx.Select(&roles, query); err != nil {
		return nil, fmt.Errorf("get all roles failed: %w", err)
	}

	return roles, nil
}

// AssignMenus 分配菜单权限
func (r *RoleRepo) AssignMenus(ctx context.Context, roleID uint64, menuIDs []uint64) error {
	return msqlx.WithTransaction(func(tx *sqlx.Tx) error {
		// 删除原有权限
		delQuery := `DELETE FROM role_menu WHERE role_id = ?`
		if _, err := tx.Exec(delQuery, roleID); err != nil {
			return err
		}

		// 添加新权限
		if len(menuIDs) > 0 {
			insertQuery := `INSERT INTO role_menu (role_id, menu_id, created_at) VALUES (?, ?, NOW())`
			for _, menuID := range menuIDs {
				if _, err := tx.Exec(insertQuery, roleID, menuID); err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// GetMenus 获取角色的菜单权限
func (r *RoleRepo) GetMenus(ctx context.Context, roleID uint64) ([]model.Menu, error) {
	query := `SELECT m.* FROM menu m 
			  INNER JOIN role_menu rm ON m.id = rm.menu_id 
			  WHERE rm.role_id = ? AND m.deleted_at IS NULL 
			  ORDER BY m.sort_order ASC`

	var menus []model.Menu
	if err := msqlx.Select(&menus, query, roleID); err != nil {
		return nil, fmt.Errorf("get role menus failed: %w", err)
	}

	return menus, nil
}

// GetPermissions 获取角色的权限标识列表
func (r *RoleRepo) GetPermissions(ctx context.Context, roleID uint64) ([]string, error) {
	query := `SELECT m.permission FROM menu m 
			  INNER JOIN role_menu rm ON m.id = rm.menu_id 
			  WHERE rm.role_id = ? AND m.permission IS NOT NULL AND m.deleted_at IS NULL`

	var permissions []string
	if err := msqlx.Select(&permissions, query, roleID); err != nil {
		return nil, fmt.Errorf("get role permissions failed: %w", err)
	}

	return permissions, nil
}
