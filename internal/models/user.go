// Package models - 用户数据模型
// Author: Activity Node Team
// Created: 2024

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRole 用户角色
type UserRole string

const (
	UserRolePlayer    UserRole = "player"    // 游戏玩家
	UserRoleOperator  UserRole = "operator"  // 运营人员
	UserRoleAdmin     UserRole = "admin"     // 游戏管理员
	UserRoleMonitor   UserRole = "monitor"   // 系统监控员
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"   // 活跃
	UserStatusInactive UserStatus = "inactive" // 非活跃
	UserStatusBanned   UserStatus = "banned"   // 封禁
	UserStatusDeleted  UserStatus = "deleted"  // 已删除
)

// User 用户模型
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username  string             `bson:"username" json:"username" validate:"required,max=50"`
	Email     string             `bson:"email" json:"email" validate:"required,email"`
	Password  string             `bson:"password" json:"-"` // 不在JSON中返回密码
	Role      UserRole           `bson:"role" json:"role"`
	Status    UserStatus         `bson:"status" json:"status"`
	Level     int                `bson:"level" json:"level" validate:"min=1"`
	Profile   UserProfile        `bson:"profile" json:"profile"`
	Stats     UserStats          `bson:"stats" json:"stats"`
	CreatedAt int64              `bson:"created_at" json:"created_at"`
	UpdatedAt int64              `bson:"updated_at" json:"updated_at"`
	LastLogin int64              `bson:"last_login" json:"last_login"`
}

// UserProfile 用户资料
type UserProfile struct {
	Nickname  string `bson:"nickname" json:"nickname"`
	Avatar    string `bson:"avatar" json:"avatar"`
	Gender    string `bson:"gender" json:"gender"`
	Birthday  string `bson:"birthday" json:"birthday"`
	Location  string `bson:"location" json:"location"`
	Signature string `bson:"signature" json:"signature"`
}

// UserStats 用户统计
type UserStats struct {
	TotalActivities     int   `bson:"total_activities" json:"total_activities"`
	CompletedActivities int   `bson:"completed_activities" json:"completed_activities"`
	TotalRewards        int   `bson:"total_rewards" json:"total_rewards"`
	LoginDays           int   `bson:"login_days" json:"login_days"`
	LastActivityTime    int64 `bson:"last_activity_time" json:"last_activity_time"`
}

// SystemConfig 系统配置模型
type SystemConfig struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Key         string             `bson:"key" json:"key" validate:"required"`
	Value       interface{}        `bson:"value" json:"value"`
	Description string             `bson:"description" json:"description"`
	UpdatedAt   int64              `bson:"updated_at" json:"updated_at"`
}

// Session 用户会话模型
type Session struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	LoginTime    int64     `json:"login_time"`
	LastActivity int64     `json:"last_activity"`
	ExpireAt     int64     `json:"expire_at"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewUser 创建新用户
func NewUser(username, email, password string) *User {
	now := time.Now().Unix()
	return &User{
		ID:        primitive.NewObjectID(),
		Username:  username,
		Email:     email,
		Password:  password,
		Role:      UserRolePlayer,
		Status:    UserStatusActive,
		Level:     1,
		Profile:   UserProfile{},
		Stats:     UserStats{},
		CreatedAt: now,
		UpdatedAt: now,
		LastLogin: now,
	}
}

// IsActive 检查用户是否活跃
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// CanParticipateActivity 检查用户是否可以参与活动
func (u *User) CanParticipateActivity(levelRequirement int) bool {
	if !u.IsActive() {
		return false
	}
	if levelRequirement > 0 && u.Level < levelRequirement {
		return false
	}
	return true
}

// UpdateLastLogin 更新最后登录时间
func (u *User) UpdateLastLogin() {
	u.LastLogin = time.Now().Unix()
	u.UpdatedAt = time.Now().Unix()
}

// UpdateLevel 更新用户等级
func (u *User) UpdateLevel(newLevel int) {
	if newLevel > u.Level {
		u.Level = newLevel
		u.UpdatedAt = time.Now().Unix()
	}
}

// IncrementActivityStats 增加活动统计
func (u *User) IncrementActivityStats(completed bool) {
	u.Stats.TotalActivities++
	if completed {
		u.Stats.CompletedActivities++
	}
	u.Stats.LastActivityTime = time.Now().Unix()
	u.UpdatedAt = time.Now().Unix()
}

// IncrementRewardStats 增加奖励统计
func (u *User) IncrementRewardStats(amount int) {
	u.Stats.TotalRewards += amount
	u.UpdatedAt = time.Now().Unix()
}

// HasPermission 检查用户权限
func (u *User) HasPermission(requiredRole UserRole) bool {
	if !u.IsActive() {
		return false
	}
	
	// 权限等级：admin > monitor > operator > player
	roleLevel := map[UserRole]int{
		UserRolePlayer:   1,
		UserRoleOperator: 2,
		UserRoleMonitor:  3,
		UserRoleAdmin:    4,
	}
	
	userLevel, exists := roleLevel[u.Role]
	if !exists {
		return false
	}
	
	requiredLevel, exists := roleLevel[requiredRole]
	if !exists {
		return false
	}
	
	return userLevel >= requiredLevel
}

// NewSession 创建新会话
func NewSession(userID, token, refreshToken, ipAddress, userAgent string, expireHours int) *Session {
	now := time.Now()
	return &Session{
		ID:           primitive.NewObjectID().Hex(),
		UserID:       userID,
		Token:        token,
		RefreshToken: refreshToken,
		LoginTime:    now.Unix(),
		LastActivity: now.Unix(),
		ExpireAt:     now.Add(time.Duration(expireHours) * time.Hour).Unix(),
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		CreatedAt:    now,
	}
}

// IsExpired 检查会话是否过期
func (s *Session) IsExpired() bool {
	return time.Now().Unix() > s.ExpireAt
}

// UpdateActivity 更新会话活动时间
func (s *Session) UpdateActivity() {
	s.LastActivity = time.Now().Unix()
}

// NewSystemConfig 创建新的系统配置
func NewSystemConfig(key string, value interface{}, description string) *SystemConfig {
	return &SystemConfig{
		ID:          primitive.NewObjectID(),
		Key:         key,
		Value:       value,
		Description: description,
		UpdatedAt:   time.Now().Unix(),
	}
}