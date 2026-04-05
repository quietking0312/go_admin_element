package service

import (
	"admin_server/internal/component"
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"admin_server/internal/utils"
	"context"
	"fmt"

	"go.uber.org/zap"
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
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=100"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	RoleId   uint64 `json:"role_id"`
	Status   int32  `json:"status"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Id       uint64 `json:"id" binding:"required"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	RoleId   uint64 `json:"role_id"`
	Status   int32  `json:"status"`
}

// Create 创建用户
func (s *UserService) Create(ctx context.Context, req *CreateUserRequest) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
		utils.WarnContext(ctx, "username already exists", zap.String("username", req.Username))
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
		Status:   int8(req.Status),
	}
	// 可空字段
	if req.Nickname != "" {
		user.Nickname = &req.Nickname
	}
	if req.Email != "" {
		user.Email = &req.Email
	}
	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = &req.Avatar
	}
	if req.RoleId != 0 {
		user.RoleId = &req.RoleId
	}

	if user.Status == 0 {
		user.Status = 1 // 默认启用
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	utils.InfoContext(ctx, "user created", zap.Uint64("user_id", user.Id), zap.String("username", req.Username))
	return user, nil
}

// GetByID 根据ID获取用户
func (s *UserService) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Update 更新用户
func (s *UserService) Update(ctx context.Context, req *UpdateUserRequest) error {
	user, err := s.userRepo.GetByID(ctx, req.Id)
	if err != nil {
		utils.WarnContext(ctx, "get user for update failed", zap.Uint64("id", req.Id), zap.Error(err))
		return err
	}

	user.Status = int8(req.Status)
	if req.Nickname != "" {
		user.Nickname = &req.Nickname
	}
	if req.Email != "" {
		user.Email = &req.Email
	}
	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = &req.Avatar
	}
	if req.RoleId != 0 {
		user.RoleId = &req.RoleId
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		utils.ErrorContext(ctx, "update user failed", zap.Uint64("id", req.Id), zap.Error(err))
		return err
	}

	utils.InfoContext(ctx, "user updated", zap.Uint64("id", req.Id))
	return nil
}

// Delete 删除用户
func (s *UserService) Delete(ctx context.Context, id uint64) error {
	return s.userRepo.Delete(ctx, id)
}

// List 获取用户列表
func (s *UserService) List(ctx context.Context, page, pageSize int, keyword string, status *int32) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	return s.userRepo.List(ctx, page, pageSize, keyword)
}

// UpdatePassword 更新密码
func (s *UserService) UpdatePassword(ctx context.Context, userId uint64, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, userId)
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

	return s.userRepo.UpdatePassword(ctx, userId, string(hashedPassword))
}

// ResetPassword 重置密码（管理员用）
func (s *UserService) ResetPassword(ctx context.Context, userId uint64, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password failed: %w", err)
	}

	return s.userRepo.UpdatePassword(ctx, userId, string(hashedPassword))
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
	ExpiresAt int64       `json:"expires_at"`
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *LoginRequest, ip string) (*LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		utils.WarnContext(ctx, "login failed: user not found", zap.String("username", req.Username))
		return nil, fmt.Errorf("username or password incorrect")
	}

	// 检查状态
	if user.Status != 1 {
		utils.WarnContext(ctx, "login failed: account disabled", zap.String("username", req.Username), zap.Uint64("user_id", user.Id))
		return nil, fmt.Errorf("account is disabled")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.WarnContext(ctx, "login failed: password incorrect", zap.String("username", req.Username), zap.Uint64("user_id", user.Id))
		return nil, fmt.Errorf("username or password incorrect")
	}

	// 更新登录信息
	if err := s.userRepo.UpdateLoginInfo(ctx, user.Id, ip); err != nil {
		utils.WarnContext(ctx, "update login info failed", zap.Uint64("user_id", user.Id), zap.Error(err))
	}

	// 获取用户角色信息
	roles := []string{}
	var roleId uint64 = 0
	if user.RoleId != nil && *user.RoleId > 0 {
		roleId = *user.RoleId
		if role, err := s.roleRepo.GetByID(ctx, *user.RoleId); err == nil {
			roles = append(roles, role.RoleCode)
		}
	}

	// 生成 JWT Token
	token, expiresAt, err := component.GenerateToken(user.Id, user.Username, roleId, roles)
	if err != nil {
		utils.ErrorContext(ctx, "generate token failed", zap.Uint64("user_id", user.Id), zap.Error(err))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	utils.InfoContext(ctx, "user login success", zap.Uint64("user_id", user.Id), zap.String("username", req.Username), zap.String("ip", ip))

	return &LoginResponse{
		User:      user,
		Token:     token,
		ExpiresAt: expiresAt.Unix(),
	}, nil
}

// GetUserPermissions 获取用户权限
func (s *UserService) GetUserPermissions(ctx context.Context, userId uint64) ([]string, error) {
	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		return nil, err
	}

	if user.RoleId == nil || *user.RoleId == 0 {
		return []string{}, nil
	}

	return s.roleRepo.GetPermissions(ctx, *user.RoleId)
}

// GetUserInfo 获取当前登录用户信息
func (s *UserService) GetUserInfo(ctx context.Context, userId uint64) (*model.User, error) {
	return s.GetByID(ctx, userId)
}

// GetUserMenus 获取用户菜单列表
func (s *UserService) GetUserMenus(ctx context.Context, userId uint64) ([]model.Menu, error) {
	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		return nil, err
	}

	if user.RoleId == nil || *user.RoleId == 0 {
		return []model.Menu{}, nil
	}

	return s.roleRepo.GetMenus(ctx, *user.RoleId)
}
