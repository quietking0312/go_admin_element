package service

import (
	"admin_server/internal/handler/pb"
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

// Create 创建用户
func (s *UserService) Create(ctx context.Context, req *pb.CreateUserRequest) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.GetByUsername(ctx, req.GetUsername()); err == nil {
		utils.WarnContext(ctx, "username already exists", zap.String("username", req.GetUsername()))
		return nil, fmt.Errorf("username already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password failed: %w", err)
	}

	user := &model.User{
		Username: req.GetUsername(),
		Password: string(hashedPassword),
		Status:   int8(req.GetStatus()),
	}
	// 可空字段
	if req.GetNickname() != "" {
		user.Nickname = &req.Nickname
	}
	if req.GetEmail() != "" {
		user.Email = &req.Email
	}
	if req.GetPhone() != "" {
		user.Phone = &req.Phone
	}
	if req.GetAvatar() != "" {
		user.Avatar = &req.Avatar
	}
	if req.GetRoleId() != 0 {
		user.RoleId = &req.RoleId
	}

	if user.Status == 0 {
		user.Status = 1 // 默认启用
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	utils.InfoContext(ctx, "user created", zap.Uint64("user_id", user.Id), zap.String("username", req.GetUsername()))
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
func (s *UserService) Update(ctx context.Context, req *pb.UpdateUserRequest) error {
	user, err := s.userRepo.GetByID(ctx, req.GetId())
	if err != nil {
		utils.WarnContext(ctx, "get user for update failed", zap.Uint64("id", req.GetId()), zap.Error(err))
		return err
	}

	user.Status = int8(req.GetStatus())
	if req.GetNickname() != "" {
		user.Nickname = &req.Nickname
	}
	if req.GetEmail() != "" {
		user.Email = &req.Email
	}
	if req.GetPhone() != "" {
		user.Phone = &req.Phone
	}
	if req.GetAvatar() != "" {
		user.Avatar = &req.Avatar
	}
	if req.GetRoleId() != 0 {
		user.RoleId = &req.RoleId
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		utils.ErrorContext(ctx, "update user failed", zap.Uint64("id", req.GetId()), zap.Error(err))
		return err
	}

	utils.InfoContext(ctx, "user updated", zap.Uint64("id", req.GetId()))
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

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *pb.LoginRequest, ip string) (*pb.LoginData, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.GetUsername())
	if err != nil {
		utils.WarnContext(ctx, "login failed: user not found", zap.String("username", req.GetUsername()))
		return nil, fmt.Errorf("username or password incorrect")
	}

	// 检查状态
	if user.Status != 1 {
		utils.WarnContext(ctx, "login failed: account disabled", zap.String("username", req.GetUsername()), zap.Uint64("user_id", user.Id))
		return nil, fmt.Errorf("account is disabled")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.GetPassword())); err != nil {
		utils.WarnContext(ctx, "login failed: password incorrect", zap.String("username", req.GetUsername()), zap.Uint64("user_id", user.Id))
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

	// 获取用户权限列表
	permissions := []string{}
	if user.RoleId != nil && *user.RoleId > 0 {
		if perms, err := s.roleRepo.GetPermissions(ctx, *user.RoleId); err == nil {
			permissions = perms
		}
	}

	// 生成 JWT Token
	token, expiresAt, err := utils.GenerateToken(user.Id, user.Username, roleId, roles, permissions)
	if err != nil {
		utils.ErrorContext(ctx, "generate token failed", zap.Uint64("user_id", user.Id), zap.Error(err))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	utils.InfoContext(ctx, "user login success", zap.Uint64("user_id", user.Id), zap.String("username", req.GetUsername()), zap.String("ip", ip))

	return &pb.LoginData{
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
