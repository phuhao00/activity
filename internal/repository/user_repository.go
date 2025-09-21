// Package repository - 用户数据仓储层
// Author: Activity Node Team
// Created: 2024

package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"activity-node/internal/database"
	"activity-node/internal/models"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	List(ctx context.Context, filter UserFilter, page, pageSize int) ([]*models.User, int64, error)
	UpdateLastLogin(ctx context.Context, id primitive.ObjectID) error
	UpdateStats(ctx context.Context, id primitive.ObjectID, stats models.UserStats) error
	GetActiveUsers(ctx context.Context, since int64) ([]*models.User, error)
	CountByRole(ctx context.Context, role models.UserRole) (int64, error)
	CountByStatus(ctx context.Context, status models.UserStatus) (int64, error)
}

// userRepository 用户仓储实现
type userRepository struct {
	mongoDB    *database.MongoDB
	redis      *database.Redis
	collection *mongo.Collection
}

// NewUserRepository 创建用户仓储实例
func NewUserRepository(mongoDB *database.MongoDB, redis *database.Redis) UserRepository {
	return &userRepository{
		mongoDB:    mongoDB,
		redis:      redis,
		collection: mongoDB.GetCollection("users"),
	}
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	user.CreatedAt = time.Now().Unix()
	user.UpdatedAt = user.CreatedAt
	user.LastLogin = user.CreatedAt

	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	user.ID = result.InsertedID.(primitive.ObjectID)

	// 缓存用户信息
	if err := r.cacheUser(ctx, user); err != nil {
		fmt.Printf("Failed to cache user: %v\n", err)
	}

	return nil
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	// 先尝试从缓存获取
	if user, err := r.getUserFromCache(ctx, id.Hex()); err == nil && user != nil {
		return user, nil
	}

	// 从数据库获取
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// 缓存用户信息
	if err := r.cacheUser(ctx, &user); err != nil {
		fmt.Printf("Failed to cache user: %v\n", err)
	}

	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return &user, nil
}

// GetByEmail 根据邮箱获取用户
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	user.UpdatedAt = time.Now().Unix()

	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": user}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// 更新缓存
	if err := r.cacheUser(ctx, user); err != nil {
		fmt.Printf("Failed to update user cache: %v\n", err)
	}

	return nil
}

// Delete 删除用户
func (r *userRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// 删除缓存
	cacheKey := fmt.Sprintf("user:cache:%s", id.Hex())
	if err := r.redis.Del(ctx, cacheKey); err != nil {
		fmt.Printf("Failed to delete user cache: %v\n", err)
	}

	return nil
}

// UserFilter 用户过滤器
type UserFilter struct {
	Role      models.UserRole   `json:"role"`
	Status    models.UserStatus `json:"status"`
	Level     int               `json:"level"`
	Keyword   string            `json:"keyword"`
	CreatedAt int64             `json:"created_at"`
}

// List 获取用户列表
func (r *userRepository) List(ctx context.Context, filter UserFilter, page, pageSize int) ([]*models.User, int64, error) {
	// 构建查询条件
	query := bson.M{}

	if filter.Role != "" {
		query["role"] = filter.Role
	}
	if filter.Status != "" {
		query["status"] = filter.Status
	}
	if filter.Level > 0 {
		query["level"] = bson.M{"$gte": filter.Level}
	}
	if filter.Keyword != "" {
		query["$or"] = []bson.M{
			{"username": bson.M{"$regex": filter.Keyword, "$options": "i"}},
			{"email": bson.M{"$regex": filter.Keyword, "$options": "i"}},
			{"profile.nickname": bson.M{"$regex": filter.Keyword, "$options": "i"}},
		}
	}
	if filter.CreatedAt > 0 {
		query["created_at"] = bson.M{"$gte": filter.CreatedAt}
	}

	// 计算总数
	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// 分页查询
	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize)).
		SetSort(bson.M{"created_at": -1})

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []*models.User
	for cursor.Next(ctx) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			return nil, 0, fmt.Errorf("failed to decode user: %w", err)
		}
		// 不返回密码
		user.Password = ""
		users = append(users, &user)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return users, total, nil
}

// UpdateLastLogin 更新最后登录时间
func (r *userRepository) UpdateLastLogin(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now().Unix()
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"last_login": now,
			"updated_at": now,
		},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	// 更新缓存中的登录时间
	cacheKey := fmt.Sprintf("user:cache:%s", id.Hex())
	if err := r.redis.HSet(ctx, cacheKey, "last_login", now); err != nil {
		fmt.Printf("Failed to update last login in cache: %v\n", err)
	}

	return nil
}

// UpdateStats 更新用户统计
func (r *userRepository) UpdateStats(ctx context.Context, id primitive.ObjectID, stats models.UserStats) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"stats":      stats,
			"updated_at": time.Now().Unix(),
		},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update user stats: %w", err)
	}

	return nil
}

// GetActiveUsers 获取活跃用户
func (r *userRepository) GetActiveUsers(ctx context.Context, since int64) ([]*models.User, error) {
	query := bson.M{
		"status":     models.UserStatusActive,
		"last_login": bson.M{"$gte": since},
	}

	cursor, err := r.collection.Find(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to find active users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []*models.User
	for cursor.Next(ctx) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			return nil, fmt.Errorf("failed to decode user: %w", err)
		}
		// 不返回密码
		user.Password = ""
		users = append(users, &user)
	}

	return users, nil
}

// CountByRole 根据角色统计用户数量
func (r *userRepository) CountByRole(ctx context.Context, role models.UserRole) (int64, error) {
	filter := bson.M{"role": role}
	return r.collection.CountDocuments(ctx, filter)
}

// CountByStatus 根据状态统计用户数量
func (r *userRepository) CountByStatus(ctx context.Context, status models.UserStatus) (int64, error) {
	filter := bson.M{"status": status}
	return r.collection.CountDocuments(ctx, filter)
}

// cacheUser 缓存用户信息
func (r *userRepository) cacheUser(ctx context.Context, user *models.User) error {
	cacheKey := fmt.Sprintf("user:cache:%s", user.ID.Hex())
	
	// 缓存基本信息（不包含密码）
	fields := map[string]interface{}{
		"username":   user.Username,
		"email":      user.Email,
		"role":       string(user.Role),
		"status":     string(user.Status),
		"level":      user.Level,
		"last_login": user.LastLogin,
		"updated_at": user.UpdatedAt,
	}

	if err := r.redis.HSet(ctx, cacheKey, fields); err != nil {
		return err
	}

	// 设置过期时间为1小时
	return r.redis.Expire(ctx, cacheKey, time.Hour)
}

// getUserFromCache 从缓存获取用户信息
func (r *userRepository) getUserFromCache(ctx context.Context, userID string) (*models.User, error) {
	cacheKey := fmt.Sprintf("user:cache:%s", userID)
	
	fields, err := r.redis.HGetAll(ctx, cacheKey)
	if err != nil || len(fields) == 0 {
		return nil, err
	}

	// 这里只返回基本信息，完整信息还是需要从数据库获取
	// 缓存主要用于快速检查用户是否存在和基本状态
	return nil, fmt.Errorf("cache hit but need full data from database")
}