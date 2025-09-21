// Package service - 服务接口定义
// Author: Activity Node Team
// Created: 2024

package service

import (
	"context"

	"activity-node/internal/models"
)

// UserService 用户服务接口
type UserService interface {
	GetUser(ctx context.Context, userID string) (*models.User, error)
	CreateUser(ctx context.Context, req *CreateUserRequest) (*models.User, error)
	UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*models.User, error)
	DeleteUser(ctx context.Context, userID string) error
	AuthenticateUser(ctx context.Context, username, password string) (*models.User, error)
	ChangePassword(ctx context.Context, userID string, oldPassword, newPassword string) error
	IncrementActivityStats(ctx context.Context, userID string, completed bool) error
	IncrementRewardStats(ctx context.Context, userID string, amount int) error
	UpdateLastLogin(ctx context.Context, userID string) error
	ListUsers(ctx context.Context, filter UserFilter, page, pageSize int) ([]*models.User, int64, error)
	GetUserStats(ctx context.Context, userID string) (*models.UserStats, error)
}

// RewardService 奖励服务接口
type RewardService interface {
	CreateUserReward(ctx context.Context, reward *models.UserReward) error
	GetUserRewards(ctx context.Context, userID string, page, pageSize int) ([]*models.UserReward, int64, error)
	ClaimReward(ctx context.Context, rewardID string, userID string) error
	GetActivityRewardStats(ctx context.Context, activityID string) (int, int, error)
	ListPendingRewards(ctx context.Context, userID string) ([]*models.UserReward, error)
	ExpireRewards(ctx context.Context) error
}

// AnalyticsService 统计分析服务接口
type AnalyticsService interface {
	GetActivityAnalytics(ctx context.Context, activityID string, timeRange TimeRange) (*ActivityAnalytics, error)
	GetUserAnalytics(ctx context.Context, userID string, timeRange TimeRange) (*UserAnalytics, error)
	GetSystemAnalytics(ctx context.Context, timeRange TimeRange) (*SystemAnalytics, error)
	RecordEvent(ctx context.Context, event *AnalyticsEvent) error
	GetDashboardData(ctx context.Context) (*DashboardData, error)
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string           `json:"username" validate:"required,max=50"`
	Email    string           `json:"email" validate:"required,email"`
	Password string           `json:"password" validate:"required,min=6"`
	Role     models.UserRole  `json:"role"`
	Profile  models.UserProfile `json:"profile"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Username *string            `json:"username,omitempty"`
	Email    *string            `json:"email,omitempty"`
	Role     *models.UserRole   `json:"role,omitempty"`
	Status   *models.UserStatus `json:"status,omitempty"`
	Level    *int               `json:"level,omitempty"`
	Profile  *models.UserProfile `json:"profile,omitempty"`
}

// UserFilter 用户过滤器
type UserFilter struct {
	Role      models.UserRole   `json:"role"`
	Status    models.UserStatus `json:"status"`
	Level     int               `json:"level"`
	Keyword   string            `json:"keyword"`
	CreatedAt int64             `json:"created_at"`
}

// TimeRange 时间范围
type TimeRange struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}

// ActivityAnalytics 活动分析数据
type ActivityAnalytics struct {
	ActivityID            string  `json:"activity_id"`
	TotalParticipants     int     `json:"total_participants"`
	NewParticipants       int     `json:"new_participants"`
	CompletionRate        float64 `json:"completion_rate"`
	AverageProgress       float64 `json:"average_progress"`
	TotalRewards          int     `json:"total_rewards"`
	ClaimedRewards        int     `json:"claimed_rewards"`
	ParticipationTrend    []int   `json:"participation_trend"`
	CompletionTrend       []int   `json:"completion_trend"`
	TopParticipants       []string `json:"top_participants"`
}

// UserAnalytics 用户分析数据
type UserAnalytics struct {
	UserID              string  `json:"user_id"`
	TotalActivities     int     `json:"total_activities"`
	CompletedActivities int     `json:"completed_activities"`
	CompletionRate      float64 `json:"completion_rate"`
	TotalRewards        int     `json:"total_rewards"`
	ClaimedRewards      int     `json:"claimed_rewards"`
	ActivityTrend       []int   `json:"activity_trend"`
	RewardTrend         []int   `json:"reward_trend"`
	FavoriteActivityTypes []string `json:"favorite_activity_types"`
}

// SystemAnalytics 系统分析数据
type SystemAnalytics struct {
	TotalUsers            int     `json:"total_users"`
	ActiveUsers           int     `json:"active_users"`
	TotalActivities       int     `json:"total_activities"`
	ActiveActivities      int     `json:"active_activities"`
	TotalParticipations   int     `json:"total_participations"`
	TotalRewards          int     `json:"total_rewards"`
	SystemLoad            float64 `json:"system_load"`
	UserGrowthTrend       []int   `json:"user_growth_trend"`
	ActivityGrowthTrend   []int   `json:"activity_growth_trend"`
	ParticipationTrend    []int   `json:"participation_trend"`
}

// AnalyticsEvent 分析事件
type AnalyticsEvent struct {
	EventType   string                 `json:"event_type"`
	UserID      string                 `json:"user_id,omitempty"`
	ActivityID  string                 `json:"activity_id,omitempty"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Timestamp   int64                  `json:"timestamp"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
}

// DashboardData 仪表板数据
type DashboardData struct {
	Overview        SystemOverview        `json:"overview"`
	RecentActivities []RecentActivity     `json:"recent_activities"`
	TopActivities   []TopActivity        `json:"top_activities"`
	UserStats       UserStatsOverview    `json:"user_stats"`
	SystemHealth    SystemHealth         `json:"system_health"`
	Alerts          []SystemAlert        `json:"alerts"`
}

// SystemOverview 系统概览
type SystemOverview struct {
	TotalUsers       int `json:"total_users"`
	ActiveUsers      int `json:"active_users"`
	TotalActivities  int `json:"total_activities"`
	ActiveActivities int `json:"active_activities"`
	TodaySignups     int `json:"today_signups"`
	TodayLogins      int `json:"today_logins"`
}

// RecentActivity 最近活动
type RecentActivity struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Participants int   `json:"participants"`
	CreatedAt   int64  `json:"created_at"`
}

// TopActivity 热门活动
type TopActivity struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Participants int     `json:"participants"`
	CompletionRate float64 `json:"completion_rate"`
}

// UserStatsOverview 用户统计概览
type UserStatsOverview struct {
	NewUsersToday    int     `json:"new_users_today"`
	ActiveUsersToday int     `json:"active_users_today"`
	RetentionRate    float64 `json:"retention_rate"`
	AverageLevel     float64 `json:"average_level"`
}

// SystemHealth 系统健康状态
type SystemHealth struct {
	CPUUsage      float64 `json:"cpu_usage"`
	MemoryUsage   float64 `json:"memory_usage"`
	DiskUsage     float64 `json:"disk_usage"`
	DatabaseStatus string  `json:"database_status"`
	RedisStatus   string  `json:"redis_status"`
	ResponseTime  float64 `json:"response_time"`
}

// SystemAlert 系统告警
type SystemAlert struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Level       string `json:"level"`
	Message     string `json:"message"`
	Timestamp   int64  `json:"timestamp"`
	Resolved    bool   `json:"resolved"`
}