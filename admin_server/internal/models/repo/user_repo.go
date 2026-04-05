package repo

import (
	"admin_server/component/msqlx"
	"admin_server/internal/models/model"
	"context"
	"fmt"
	"time"
)

// UserRepo 用户数据访问层
type UserRepo struct{}

// NewUserRepo 创建用户仓库实例
func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO user (username, password, nickname, email, phone, avatar, role_id, status, created_at, updated_at) 
			  VALUES (:username, :password, :nickname, :email, :phone, :avatar, :role_id, :status, NOW(), NOW())`

	result, err := msqlx.NamedExec(query, user)
	if err != nil {
		return fmt.Errorf("create user failed: %w", err)
	}

	id, _ := result.LastInsertId()
	user.Id = uint64(id)
	return nil
}

// GetByID 根据ID获取用户
func (r *UserRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	query := `SELECT * FROM user WHERE id = ? AND deleted_at IS NULL`

	var user model.User
	if err := msqlx.Get(&user, query, id); err != nil {
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT * FROM user WHERE username = ? AND deleted_at IS NULL`

	var user model.User
	if err := msqlx.Get(&user, query, username); err != nil {
		return nil, fmt.Errorf("get user by username failed: %w", err)
	}

	return &user, nil
}

// Update 更新用户
func (r *UserRepo) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE user SET 
		nickname = :nickname,
		email = :email,
		phone = :phone,
		avatar = :avatar,
		role_id = :role_id,
		status = :status,
		updated_at = NOW()
	WHERE id = :id AND deleted_at IS NULL`

	_, err := msqlx.NamedExec(query, user)
	if err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}

	return nil
}

// Delete 软删除用户
func (r *UserRepo) Delete(ctx context.Context, id uint64) error {
	query := `UPDATE user SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	_, err := msqlx.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete user failed: %w", err)
	}

	return nil
}

// List 获取用户列表
func (r *UserRepo) List(ctx context.Context, page, pageSize int, keyword string) ([]model.User, int64, error) {
	var args []interface{}
	whereClause := "WHERE deleted_at IS NULL"

	if keyword != "" {
		whereClause += " AND (username LIKE ? OR nickname LIKE ? OR email LIKE ?)"
		pattern := "%" + keyword + "%"
		args = append(args, pattern, pattern, pattern)
	}

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM user " + whereClause
	var total int64
	if err := msqlx.Get(&total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count users failed: %w", err)
	}

	// 获取列表
	query := fmt.Sprintf(`SELECT * FROM user %s ORDER BY created_at DESC LIMIT ? OFFSET ?`, whereClause)
	args = append(args, pageSize, (page-1)*pageSize)

	var users []model.User
	if err := msqlx.Select(&users, query, args...); err != nil {
		return nil, 0, fmt.Errorf("list users failed: %w", err)
	}

	return users, total, nil
}

// UpdatePassword 更新密码
func (r *UserRepo) UpdatePassword(ctx context.Context, id uint64, password string) error {
	query := `UPDATE user SET password = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	_, err := msqlx.Exec(query, password, id)
	if err != nil {
		return fmt.Errorf("update password failed: %w", err)
	}

	return nil
}

// UpdateLoginInfo 更新登录信息
func (r *UserRepo) UpdateLoginInfo(ctx context.Context, id uint64, ip string) error {
	query := `UPDATE user SET last_login_time = ?, last_login_ip = ? WHERE id = ?`

	_, err := msqlx.Exec(query, time.Now(), ip, id)
	if err != nil {
		return fmt.Errorf("update login info failed: %w", err)
	}

	return nil
}

// ListWithRole 获取用户列表（包含角色信息）
func (r *UserRepo) ListWithRole(ctx context.Context, page, pageSize int) ([]model.User, int64, error) {
	// 获取总数
	var total int64
	countQuery := `SELECT COUNT(*) FROM user WHERE deleted_at IS NULL`
	if err := msqlx.GetContext(ctx, &total, countQuery); err != nil {
		return nil, 0, err
	}

	// 获取列表
	query := `SELECT * FROM user WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT ? OFFSET ?`

	var users []model.User
	if err := msqlx.SelectContext(ctx, &users, query, pageSize, (page-1)*pageSize); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
