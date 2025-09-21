// Package service - 用户业务服务层
// Author: Activity Node Team
// Created: 2024

package service

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"activity-node/internal/models"
	"activity-node/internal/repository"
)

// userService 用户服务实现
type userService struct {
	userRepo repository.UserRepository
}

// NewUserService 创建用户服务实例
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GetUser 获取用户
func (s *userService) GetUser(ctx context.Context, userID string) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, objectID)
	if err != nil {
		return nil, err
	}

	// 不返回密码
	user.Password = ""
	return user, nil
}

// CreateUser 创建用户
func (s *userService) CreateUser(ctx context.Context, req *CreateUserRequest) (*models.User, error) {
	// 检查用户名是否已存在
	if existingUser, _ := s.userRepo.GetByUsername(ctx, req.Username); existingUser != nil {
		return nil, fmt.Errorf("username already exists")
	}

	// 检查邮箱是否已存在
	if existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email); existingUser != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建用户
	user := models.NewUser(req.Username, req.Email, string(hashedPassword))
	if req.Role != "" {
		user.Role = req.Role
	}
	user.Profile = req.Profile

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// 不返回密码
	user.Password = ""
	return user, nil
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*models.User, error) {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Username != nil {
		// 检查用户名是否已被其他用户使用
		if existingUser, _ := s.userRepo.GetByUsername(ctx, *req.Username); existingUser != nil && existingUser.ID != user.ID {
			return nil, fmt.Errorf("username already exists")
		}
		user.Username = *req.Username
	}
	if req.Email != nil {
		// 检查邮箱是否已被其他用户使用
		if existingUser, _ := s.userRepo.GetByEmail(ctx, *req.Email); existingUser != nil && existingUser.ID != user.ID {
			return nil, fmt.Errorf("email already exists")
		}
		user.Email = *req.Email
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	if req.Level != nil {
		user.Level = *req.Level
	}
	if req.Profile != nil {
		user.Profile = *req.Profile
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// 不返回密码
	user.Password = ""
	return user, nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(ctx context.Context, userID string) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	// 检查用户状态，只有非活跃用户可以删除
	if user.Status == models.UserStatusActive {
		return fmt.Errorf("cannot delete active user")
	}

	return s.userRepo.Delete(ctx, user.ID)
}

// AuthenticateUser 用户认证
func (s *userService) AuthenticateUser(ctx context.Context, email, password string) (*models.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if !user.IsActive() {
		return nil, fmt.Errorf("user account is inactive")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 更新最后登录时间
	user.UpdateLastLogin()
	if err := s.userRepo.Update(ctx, user); err != nil {
		// 记录错误但不影响登录
		fmt.Printf("Failed to update last login time: %v", err)
	}

	return user, nil
}

// ChangePassword 修改密码
func (s *userService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	// 获取完整用户信息（包含密码）
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	fullUser, err := s.userRepo.GetByID(ctx, objectID)
	if err != nil {
		return err
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(fullUser.Password), []byte(oldPassword)); err != nil {
		return fmt.Errorf("invalid old password")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 更新密码
	fullUser.Password = string(hashedPassword)
	fullUser.UpdatedAt = time.Now().Unix()

	return s.userRepo.Update(ctx, fullUser)
}



// IncrementActivityStats 增加活动统计
func (s *userService) IncrementActivityStats(ctx context.Context, userID string, completed bool) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	user.IncrementActivityStats(completed)

	return s.userRepo.UpdateStats(ctx, user.ID, user.Stats)
}

// IncrementRewardStats 增加奖励统计
func (s *userService) IncrementRewardStats(ctx context.Context, userID string, amount int) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	user.IncrementRewardStats(amount)

	return s.userRepo.UpdateStats(ctx, user.ID, user.Stats)
}

// UpdateLastLogin 更新最后登录时间
func (s *userService) UpdateLastLogin(ctx context.Context, userID string) error {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	return s.userRepo.UpdateLastLogin(ctx, objectID)
}

// ListUsers 获取用户列表
func (s *userService) ListUsers(ctx context.Context, filter UserFilter, page, pageSize int) ([]*models.User, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// 转换为仓储层的过滤器类型
	repoFilter := repository.UserFilter{
		Role:      filter.Role,
		Status:    filter.Status,
		Level:     filter.Level,
		Keyword:   filter.Keyword,
		CreatedAt: filter.CreatedAt,
	}

	return s.userRepo.List(ctx, repoFilter, page, pageSize)
}

// GetUserStats 获取用户统计
func (s *userService) GetUserStats(ctx context.Context, userID string) (*models.UserStats, error) {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &user.Stats, nil
}

// GetActiveUsers 获取活跃用户
func (s *userService) GetActiveUsers(ctx context.Context, since time.Duration) ([]*models.User, error) {
	sinceTime := time.Now().Add(-since).Unix()
	return s.userRepo.GetActiveUsers(ctx, sinceTime)
}

// GetUsersByRole 根据角色获取用户
func (s *userService) GetUsersByRole(ctx context.Context, role models.UserRole) ([]*models.User, error) {
	filter := repository.UserFilter{Role: role}
	users, _, err := s.userRepo.List(ctx, filter, 1, 1000) // 获取前1000个用户
	return users, err
}

// CountUsersByRole 根据角色统计用户数量
func (s *userService) CountUsersByRole(ctx context.Context, role models.UserRole) (int64, error) {
	return s.userRepo.CountByRole(ctx, role)
}

// CountUsersByStatus 根据状态统计用户数量
func (s *userService) CountUsersByStatus(ctx context.Context, status models.UserStatus) (int64, error) {
	return s.userRepo.CountByStatus(ctx, status)
}

// BanUser 封禁用户
func (s *userService) BanUser(ctx context.Context, userID string) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	user.Status = models.UserStatusBanned
	user.UpdatedAt = time.Now().Unix()

	return s.userRepo.Update(ctx, user)
}

// UnbanUser 解封用户
func (s *userService) UnbanUser(ctx context.Context, userID string) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	user.Status = models.UserStatusActive
	user.UpdatedAt = time.Now().Unix()

	return s.userRepo.Update(ctx, user)
}



// ResetPassword 重置密码
func (s *userService) ResetPassword(ctx context.Context, userID, newPassword string) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	user.Password = string(hashedPassword)
	user.UpdatedAt = time.Now().Unix()

	// 获取完整用户信息（包含密码）
	fullUser, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	fullUser.Password = string(hashedPassword)
	fullUser.UpdatedAt = time.Now().Unix()

	return s.userRepo.Update(ctx, fullUser)
}

// UpdateUserLevel 更新用户等级
func (s *userService) UpdateUserLevel(ctx context.Context, userID string, newLevel int) error {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	user.UpdateLevel(newLevel)

	// 获取完整用户信息
	fullUser, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	fullUser.Level = newLevel
	fullUser.UpdatedAt = time.Now().Unix()

	return s.userRepo.Update(ctx, fullUser)
}