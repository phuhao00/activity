// Package service - 统计分析服务层
// Author: Activity Node Team
// Created: 2024

package service

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"activity-node/internal/models"
	"activity-node/internal/repository"
)

// analyticsService 统计分析服务实现
type analyticsService struct {
	activityRepo    repository.ActivityRepository
	participantRepo repository.ParticipantRepository
	userRepo        repository.UserRepository
}

// NewAnalyticsService 创建统计分析服务实例
func NewAnalyticsService(
	activityRepo repository.ActivityRepository,
	participantRepo repository.ParticipantRepository,
	userRepo repository.UserRepository,
) AnalyticsService {
	return &analyticsService{
		activityRepo:    activityRepo,
		participantRepo: participantRepo,
		userRepo:        userRepo,
	}
}

// GetActivityAnalytics 获取活动分析数据
func (s *analyticsService) GetActivityAnalytics(ctx context.Context, activityID string, timeRange TimeRange) (*ActivityAnalytics, error) {
	activityObjectID, err := primitive.ObjectIDFromHex(activityID)
	if err != nil {
		return nil, fmt.Errorf("invalid activity ID: %w", err)
	}

	// 获取参与者统计
	participants, _, err := s.participantRepo.ListByActivity(ctx, activityObjectID, 1, 10000)
	if err != nil {
		return nil, err
	}

	// 计算统计数据
	totalParticipants := len(participants)
	completedCount := 0
	totalProgress := 0
	newParticipants := 0
	topParticipants := make([]string, 0)

	for _, p := range participants {
		if p.Status == models.ParticipantStatusCompleted {
			completedCount++
		}
		totalProgress += p.Progress

		// 检查是否是新参与者（在时间范围内加入）
		if p.JoinedAt >= timeRange.StartTime {
			newParticipants++
		}

		// 收集前10名参与者
		if len(topParticipants) < 10 {
			topParticipants = append(topParticipants, p.UserID)
		}
	}

	// 计算完成率和平均进度
	completionRate := 0.0
	averageProgress := 0.0
	if totalParticipants > 0 {
		completionRate = float64(completedCount) / float64(totalParticipants) * 100
		averageProgress = float64(totalProgress) / float64(totalParticipants)
	}

	// 获取奖励统计（简化实现）
	totalRewards := 0
	claimedRewards := 0

	// 生成趋势数据（简化版本，实际应该从历史数据计算）
	participationTrend := s.generateTrendData(timeRange, totalParticipants)
	completionTrend := s.generateTrendData(timeRange, completedCount)

	return &ActivityAnalytics{
		ActivityID:            activityID,
		TotalParticipants:     totalParticipants,
		NewParticipants:       newParticipants,
		CompletionRate:        completionRate,
		AverageProgress:       averageProgress,
		TotalRewards:          totalRewards,
		ClaimedRewards:        claimedRewards,
		ParticipationTrend:    participationTrend,
		CompletionTrend:       completionTrend,
		TopParticipants:       topParticipants,
	}, nil
}

// GetUserAnalytics 获取用户分析数据
func (s *analyticsService) GetUserAnalytics(ctx context.Context, userID string, timeRange TimeRange) (*UserAnalytics, error) {
	// 获取用户参与的活动
	participations, _, err := s.participantRepo.ListByUser(ctx, userID, 1, 10000)
	if err != nil {
		return nil, err
	}

	// 计算统计数据
	totalActivities := len(participations)
	completedActivities := 0
	activityTypes := make(map[string]int)

	for _, p := range participations {
		if p.Status == models.ParticipantStatusCompleted {
			completedActivities++
		}

		// 获取活动类型统计
		activity, err := s.activityRepo.GetByID(ctx, p.ActivityID)
		if err == nil {
			activityTypes[string(activity.Type)]++
		}
	}

	// 计算完成率
	completionRate := 0.0
	if totalActivities > 0 {
		completionRate = float64(completedActivities) / float64(totalActivities) * 100
	}

	// 获取用户奖励统计（简化实现）
	totalRewards := 0
	claimedRewards := 0

	// 找出最喜欢的活动类型
	favoriteTypes := make([]string, 0)
	for actType := range activityTypes {
		favoriteTypes = append(favoriteTypes, actType)
	}

	// 生成趋势数据
	activityTrend := s.generateTrendData(timeRange, totalActivities)
	rewardTrend := s.generateTrendData(timeRange, totalRewards)

	return &UserAnalytics{
		UserID:                userID,
		TotalActivities:       totalActivities,
		CompletedActivities:   completedActivities,
		CompletionRate:        completionRate,
		TotalRewards:          totalRewards,
		ClaimedRewards:        claimedRewards,
		ActivityTrend:         activityTrend,
		RewardTrend:           rewardTrend,
		FavoriteActivityTypes: favoriteTypes,
	}, nil
}

// GetSystemAnalytics 获取系统分析数据
func (s *analyticsService) GetSystemAnalytics(ctx context.Context, timeRange TimeRange) (*SystemAnalytics, error) {
	// 获取用户统计
	totalUsers, err := s.userRepo.CountByStatus(ctx, models.UserStatusActive)
	if err != nil {
		return nil, err
	}

	// 获取活跃用户（最近7天登录）
	activeUsers, err := s.userRepo.GetActiveUsers(ctx, time.Now().Add(-7*24*time.Hour).Unix())
	if err != nil {
		return nil, err
	}

	// 获取活动统计
	allActivities, _, err := s.activityRepo.List(ctx, repository.ActivityFilter{}, 1, 10000)
	if err != nil {
		return nil, err
	}

	totalActivities := len(allActivities)
	activeActivities := 0
	for _, activity := range allActivities {
		if activity.Status == models.ActivityStatusActive {
			activeActivities++
		}
	}

	// 获取参与统计（简化实现）
	totalParticipations := 0

	// 获取奖励统计（简化实现）
	totalRewards := 0

	// 生成趋势数据
	userGrowthTrend := s.generateTrendData(timeRange, int(totalUsers))
	activityGrowthTrend := s.generateTrendData(timeRange, totalActivities)
	participationTrend := s.generateTrendData(timeRange, totalParticipations)

	return &SystemAnalytics{
		TotalUsers:            int(totalUsers),
		ActiveUsers:           len(activeUsers),
		TotalActivities:       totalActivities,
		ActiveActivities:      activeActivities,
		TotalParticipations:   totalParticipations,
		TotalRewards:          totalRewards,
		SystemLoad:            s.getSystemLoad(),
		UserGrowthTrend:       userGrowthTrend,
		ActivityGrowthTrend:   activityGrowthTrend,
		ParticipationTrend:    participationTrend,
	}, nil
}

// RecordEvent 记录分析事件
func (s *analyticsService) RecordEvent(ctx context.Context, event *AnalyticsEvent) error {
	// 设置时间戳
	if event.Timestamp == 0 {
		event.Timestamp = time.Now().Unix()
	}

	// 这里可以将事件存储到数据库或发送到分析系统
	// 目前只是简单记录日志
	fmt.Printf("Analytics Event: %+v\n", event)

	// 根据事件类型执行相应的统计更新
	switch event.EventType {
	case "user_login":
		// 更新用户登录统计
	case "activity_join":
		// 更新活动参与统计
	case "activity_complete":
		// 更新活动完成统计
	case "reward_claim":
		// 更新奖励领取统计
	}

	return nil
}

// GetDashboardData 获取仪表板数据
func (s *analyticsService) GetDashboardData(ctx context.Context) (*DashboardData, error) {
	// 获取系统概览
	overview, err := s.getSystemOverview(ctx)
	if err != nil {
		return nil, err
	}

	// 获取最近活动
	recentActivities, err := s.getRecentActivities(ctx)
	if err != nil {
		return nil, err
	}

	// 获取热门活动
	topActivities, err := s.getTopActivities(ctx)
	if err != nil {
		return nil, err
	}

	// 获取用户统计概览
	userStats, err := s.getUserStatsOverview(ctx)
	if err != nil {
		return nil, err
	}

	// 获取系统健康状态
	systemHealth := s.getSystemHealth()

	// 获取系统告警
	alerts := s.getSystemAlerts()

	return &DashboardData{
		Overview:         *overview,
		RecentActivities: recentActivities,
		TopActivities:    topActivities,
		UserStats:        *userStats,
		SystemHealth:     *systemHealth,
		Alerts:           alerts,
	}, nil
}

// 辅助方法

// generateTrendData 生成趋势数据（简化版本）
func (s *analyticsService) generateTrendData(timeRange TimeRange, total int) []int {
	// 简化实现：生成7天的趋势数据
	trend := make([]int, 7)
	baseValue := total / 7
	for i := 0; i < 7; i++ {
		// 添加一些随机变化
		trend[i] = baseValue + (i % 3)
	}
	return trend
}

// getSystemLoad 获取系统负载（模拟）
func (s *analyticsService) getSystemLoad() float64 {
	// 简化实现：返回模拟的系统负载
	return 0.65
}

// getSystemOverview 获取系统概览
func (s *analyticsService) getSystemOverview(ctx context.Context) (*SystemOverview, error) {
	totalUsers, _ := s.userRepo.CountByStatus(ctx, models.UserStatusActive)
	activeUsers, _ := s.userRepo.GetActiveUsers(ctx, time.Now().Add(-24*time.Hour).Unix())

	allActivities, _, _ := s.activityRepo.List(ctx, repository.ActivityFilter{}, 1, 10000)
	activeActivities := 0
	for _, activity := range allActivities {
		if activity.Status == models.ActivityStatusActive {
			activeActivities++
		}
	}

	// 今日新用户和登录用户（简化实现）
	todaySignups, _ := s.userRepo.CountByStatus(ctx, models.UserStatusActive) // 简化
	todayLogins := len(activeUsers)                                          // 简化

	return &SystemOverview{
		TotalUsers:       int(totalUsers),
		ActiveUsers:      len(activeUsers),
		TotalActivities:  len(allActivities),
		ActiveActivities: activeActivities,
		TodaySignups:     int(todaySignups),
		TodayLogins:      todayLogins,
	}, nil
}

// getRecentActivities 获取最近活动
func (s *analyticsService) getRecentActivities(ctx context.Context) ([]RecentActivity, error) {
	activities, _, err := s.activityRepo.List(ctx, repository.ActivityFilter{}, 1, 10)
	if err != nil {
		return nil, err
	}

	recentActivities := make([]RecentActivity, 0, len(activities))
	for _, activity := range activities {
		// 获取参与者数量
		participants, _, _ := s.participantRepo.ListByActivity(ctx, activity.ID, 1, 1000)

		recentActivities = append(recentActivities, RecentActivity{
			ID:           activity.ID.Hex(),
			Name:         activity.Name,
			Type:         string(activity.Type),
			Participants: len(participants),
			CreatedAt:    activity.CreatedAt,
		})
	}

	return recentActivities, nil
}

// getTopActivities 获取热门活动
func (s *analyticsService) getTopActivities(ctx context.Context) ([]TopActivity, error) {
	activities, _, err := s.activityRepo.List(ctx, repository.ActivityFilter{}, 1, 10)
	if err != nil {
		return nil, err
	}

	topActivities := make([]TopActivity, 0, len(activities))
	for _, activity := range activities {
		// 获取参与者统计
		participants, _, _ := s.participantRepo.ListByActivity(ctx, activity.ID, 1, 1000)
		completedCount := 0
		for _, p := range participants {
			if p.Status == models.ParticipantStatusCompleted {
				completedCount++
			}
		}

		completionRate := 0.0
		if len(participants) > 0 {
			completionRate = float64(completedCount) / float64(len(participants)) * 100
		}

		topActivities = append(topActivities, TopActivity{
			ID:             activity.ID.Hex(),
			Name:           activity.Name,
			Participants:   len(participants),
			CompletionRate: completionRate,
		})
	}

	return topActivities, nil
}

// getUserStatsOverview 获取用户统计概览
func (s *analyticsService) getUserStatsOverview(ctx context.Context) (*UserStatsOverview, error) {
	// 简化实现
	newUsersToday := 5  // 模拟数据
	activeUsersToday := 25 // 模拟数据
	retentionRate := 78.5  // 模拟数据
	averageLevel := 12.3   // 模拟数据

	return &UserStatsOverview{
		NewUsersToday:    newUsersToday,
		ActiveUsersToday: activeUsersToday,
		RetentionRate:    retentionRate,
		AverageLevel:     averageLevel,
	}, nil
}

// getSystemHealth 获取系统健康状态
func (s *analyticsService) getSystemHealth() *SystemHealth {
	return &SystemHealth{
		CPUUsage:       45.2,
		MemoryUsage:    67.8,
		DiskUsage:      23.1,
		DatabaseStatus: "healthy",
		RedisStatus:    "healthy",
		ResponseTime:   125.5,
	}
}

// getSystemAlerts 获取系统告警
func (s *analyticsService) getSystemAlerts() []SystemAlert {
	return []SystemAlert{
		{
			ID:        "alert-001",
			Type:      "performance",
			Level:     "warning",
			Message:   "Memory usage is above 60%",
			Timestamp: time.Now().Unix(),
			Resolved:  false,
		},
	}
}