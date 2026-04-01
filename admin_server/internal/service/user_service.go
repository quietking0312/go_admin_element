package service

import (
	"admin_server/internal/component"
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// UserService 用户业务逻辑层
type UserService struct {
	userRepo *repo.UserRepo
	roleRepo *repo.RoleRepo
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		userRepo: repo.NewUserRepo(),
		roleRepo: repo.NewRoleRepo(),
	}
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string  `json:"username" binding:"required,min=3,max=50"`
	Password string  `json:"password" binding:"required,min=6,max=100"`
	Nickname *string `json:"nickname"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Avatar   *string `json:"avatar"`
	RoleID   *uint64 `json:"role_id"`
	Status   int8    `json:"status"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	ID       uint64  `json:"id" binding:"required"`
	Nickname *string `json:"nickname"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Avatar   *string `json:"avatar"`
	RoleID   *uint64 `json:"role_id"`
	Status   int8    `json:"status"`
}

// Create 创建用户
func (s *UserService) Create(req *CreateUserRequest) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.GetByUsername(req.Username); err == nil {
		return nil, fmt.Errorf("username already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password failed: %w", err)
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
		RoleID:   req.RoleID,
		Status:   req.Status,
	}

	if user.Status == 0 {
		user.Status = 1 // 默认启用
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetByID 根据ID获取用户
func (s *UserService) GetByID(id uint64) (*model.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 加载角色信息
	if user.RoleID != nil && *user.RoleID > 0 {
		role, err := s.roleRepo.GetByID(*user.RoleID)
		if err == nil {
			user.Role = role
		}
	}

	return user, nil
}

// Update 更新用户
func (s *UserService) Update(req *UpdateUserRequest) error {
	user, err := s.userRepo.GetByID(req.ID)
	if err != nil {
		return err
	}

	user.Nickname = req.Nickname
	user.Email = req.Email
	user.Phone = req.Phone
	user.Avatar = req.Avatar
	user.RoleID = req.RoleID
	user.Status = req.Status

	return s.userRepo.Update(user)
}

// Delete 删除用户
func (s *UserService) Delete(id uint64) error {
	return s.userRepo.Delete(id)
}

// List 获取用户列表
func (s *UserService) List(page, pageSize int, keyword string) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	return s.userRepo.List(page, pageSize, keyword)
}

// UpdatePassword 更新密码
func (s *UserService) UpdatePassword(userID uint64, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return fmt.Errorf("old password incorrect")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password failed: %w", err)
	}

	return s.userRepo.UpdatePassword(userID, string(hashedPassword))
}

// ResetPassword 重置密码（管理员用）
func (s *UserService) ResetPassword(userID uint64, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password failed: %w", err)
	}

	return s.userRepo.UpdatePassword(userID, string(hashedPassword))
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User      *model.User `json:"user"`
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
}

// Login 用户登录
func (s *UserService) Login(req *LoginRequest, ip string) (*LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("username or password incorrect")
	}

	// 检查状态
	if user.Status != 1 {
		return nil, fmt.Errorf("account is disabled")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("username or password incorrect")
	}

	// 更新登录信息
	s.userRepo.UpdateLoginInfo(user.ID, ip)

	// 获取用户角色信息
	roles := []string{}
	if user.Role != nil {
		roles = append(roles, user.Role.RoleCode)
	}

	// 获取角色ID
	var roleID uint64 = 0
	if user.RoleID != nil {
		roleID = *user.RoleID
	}

	// 生成 JWT Token
	token, expiresAt, err := component.GenerateToken(user.ID, user.Username, roleID, roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &LoginResponse{
		User:      user,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

// GetUserPermissions 获取用户权限
func (s *UserService) GetUserPermissions(userID uint64) ([]string, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	if user.RoleID == nil || *user.RoleID == 0 {
		return []string{}, nil
	}

	return s.roleRepo.GetPermissions(*user.RoleID)
}

// LoadUserWithRole 加载用户及其角色信息
func (s *UserService) LoadUserWithRole(ctx context.Context, page, pageSize int) ([]model.User, int64, error) {
	return s.userRepo.ListWithRole(ctx, page, pageSize)
}
