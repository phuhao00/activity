// Package service - 活动业务服务层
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

// ActivityService 活动服务接口
type ActivityService interface {
	CreateActivity(ctx context.Context, req *CreateActivityRequest) (*models.Activity, error)
	GetActivity(ctx context.Context, id string) (*models.Activity, error)
	UpdateActivity(ctx context.Context, id string, req *UpdateActivityRequest) (*models.Activity, error)
	DeleteActivity(ctx context.Context, id string) error
	ListActivities(ctx context.Context, filter repository.ActivityFilter, page, pageSize int) ([]*models.Activity, int64, error)
	GetActiveActivities(ctx context.Context) ([]*models.Activity, error)
	JoinActivity(ctx context.Context, activityID, userID string) (*models.ActivityParticipant, error)
	GetActivityProgress(ctx context.Context, activityID, userID string) (*models.ActivityParticipant, error)
	UpdateActivityProgress(ctx context.Context, activityID, userID string, progress int) error
	PublishActivity(ctx context.Context, id string) error
	PauseActivity(ctx context.Context, id string) error
	EndActivity(ctx context.Context, id string) error
	GetActivityStats(ctx context.Context, id string) (*ActivityStats, error)
}

// CreateActivityRequest 创建活动请求
type CreateActivityRequest struct {
	Name      string                 `json:"name" validate:"required,max=100"`
	Type      models.ActivityType    `json:"type" validate:"required"`
	StartTime int64                  `json:"start_time" validate:"required"`
	EndTime   int64                  `json:"end_time" validate:"required"`
	Rules     models.ActivityRules   `json:"rules"`
	Rewards   []models.ActivityReward `json:"rewards"`
}

// UpdateActivityRequest 更新活动请求
type UpdateActivityRequest struct {
	Name      *string                 `json:"name,omitempty"`
	StartTime *int64                  `json:"start_time,omitempty"`
	EndTime   *int64                  `json:"end_time,omitempty"`
	Rules     *models.ActivityRules   `json:"rules,omitempty"`
	Rewards   *[]models.ActivityReward `json:"rewards,omitempty"`
}

// ActivityStats 活动统计信息
type ActivityStats struct {
	TotalParticipants     int     `json:"total_participants"`
	ActiveParticipants    int     `json:"active_participants"`
	CompletedParticipants int     `json:"completed_participants"`
	CompletionRate        float64 `json:"completion_rate"`
	TotalRewards          int     `json:"total_rewards"`
	ClaimedRewards        int     `json:"claimed_rewards"`
}

// activityService 活动服务实现
type activityService struct {
	activityRepo     repository.ActivityRepository
	participantRepo  repository.ParticipantRepository
	userService      UserService
	rewardService    RewardService
}

// NewActivityService 创建活动服务实例
func NewActivityService(
	activityRepo repository.ActivityRepository,
	participantRepo repository.ParticipantRepository,
	userService UserService,
	rewardService RewardService,
) ActivityService {
	return &activityService{
		activityRepo:    activityRepo,
		participantRepo: participantRepo,
		userService:     userService,
		rewardService:   rewardService,
	}
}

// CreateActivity 创建活动
func (s *activityService) CreateActivity(ctx context.Context, req *CreateActivityRequest) (*models.Activity, error) {
	// 验证时间
	if req.EndTime <= req.StartTime {
		return nil, fmt.Errorf("end time must be after start time")
	}

	if req.StartTime <= time.Now().Unix() {
		return nil, fmt.Errorf("start time must be in the future")
	}

	// 创建活动
	activity := models.NewActivity(req.Name, req.Type, req.StartTime, req.EndTime)
	activity.Rules = req.Rules
	activity.Rewards = req.Rewards

	// 为奖励生成ID
	for i := range activity.Rewards {
		activity.Rewards[i].ID = primitive.NewObjectID()
		activity.Rewards[i].CreatedAt = time.Now().Unix()
	}

	if err := s.activityRepo.Create(ctx, activity); err != nil {
		return nil, fmt.Errorf("failed to create activity: %w", err)
	}

	return activity, nil
}

// GetActivity 获取活动
func (s *activityService) GetActivity(ctx context.Context, id string) (*models.Activity, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid activity ID: %w", err)
	}

	return s.activityRepo.GetByID(ctx, objectID)
}

// UpdateActivity 更新活动
func (s *activityService) UpdateActivity(ctx context.Context, id string, req *UpdateActivityRequest) (*models.Activity, error) {
	activity, err := s.GetActivity(ctx, id)
	if err != nil {
		return nil, err
	}

	// 检查活动状态，只有草稿状态的活动可以修改
	if activity.Status != models.ActivityStatusDraft {
		return nil, fmt.Errorf("only draft activities can be updated")
	}

	// 更新字段
	if req.Name != nil {
		activity.Name = *req.Name
	}
	if req.StartTime != nil {
		activity.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		activity.EndTime = *req.EndTime
	}
	if req.Rules != nil {
		activity.Rules = *req.Rules
	}
	if req.Rewards != nil {
		activity.Rewards = *req.Rewards
		// 为新奖励生成ID
		for i := range activity.Rewards {
			if activity.Rewards[i].ID.IsZero() {
				activity.Rewards[i].ID = primitive.NewObjectID()
				activity.Rewards[i].CreatedAt = time.Now().Unix()
			}
		}
	}

	// 验证时间
	if activity.EndTime <= activity.StartTime {
		return nil, fmt.Errorf("end time must be after start time")
	}

	if err := s.activityRepo.Update(ctx, activity); err != nil {
		return nil, fmt.Errorf("failed to update activity: %w", err)
	}

	return activity, nil
}

// DeleteActivity 删除活动
func (s *activityService) DeleteActivity(ctx context.Context, id string) error {
	activity, err := s.GetActivity(ctx, id)
	if err != nil {
		return err
	}

	// 检查活动状态，只有草稿状态的活动可以删除
	if activity.Status != models.ActivityStatusDraft {
		return fmt.Errorf("only draft activities can be deleted")
	}

	objectID, _ := primitive.ObjectIDFromHex(id)
	return s.activityRepo.Delete(ctx, objectID)
}

// ListActivities 获取活动列表
func (s *activityService) ListActivities(ctx context.Context, filter repository.ActivityFilter, page, pageSize int) ([]*models.Activity, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	return s.activityRepo.List(ctx, filter, page, pageSize)
}

// GetActiveActivities 获取活跃的活动
func (s *activityService) GetActiveActivities(ctx context.Context) ([]*models.Activity, error) {
	return s.activityRepo.GetActiveActivities(ctx)
}

// JoinActivity 参与活动
func (s *activityService) JoinActivity(ctx context.Context, activityID, userID string) (*models.ActivityParticipant, error) {
	// 获取活动信息
	activity, err := s.GetActivity(ctx, activityID)
	if err != nil {
		return nil, err
	}

	// 获取用户信息
	user, err := s.userService.GetUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// 检查是否已经参与
	existingParticipant, _ := s.participantRepo.GetByActivityAndUser(ctx, activity.ID, userID)
	if existingParticipant != nil {
		return nil, fmt.Errorf("already participated in this activity")
	}

	// 获取当前参与人数
	participantCount, err := s.participantRepo.CountByActivity(ctx, activity.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get participant count: %w", err)
	}

	// 检查是否可以参与
	if !activity.CanParticipate(user.Level, int(participantCount)) {
		return nil, fmt.Errorf("cannot participate in this activity")
	}

	// 创建参与记录
	participant := models.NewActivityParticipant(activity.ID, userID)
	if err := s.participantRepo.Create(ctx, participant); err != nil {
		return nil, fmt.Errorf("failed to create participant: %w", err)
	}

	// 更新用户统计
	if err := s.userService.IncrementActivityStats(ctx, userID, false); err != nil {
		fmt.Printf("Failed to update user stats: %v\n", err)
	}

	return participant, nil
}

// GetActivityProgress 获取活动进度
func (s *activityService) GetActivityProgress(ctx context.Context, activityID, userID string) (*models.ActivityParticipant, error) {
	activityObjectID, err := primitive.ObjectIDFromHex(activityID)
	if err != nil {
		return nil, fmt.Errorf("invalid activity ID: %w", err)
	}

	return s.participantRepo.GetByActivityAndUser(ctx, activityObjectID, userID)
}

// UpdateActivityProgress 更新活动进度
func (s *activityService) UpdateActivityProgress(ctx context.Context, activityID, userID string, progress int) error {
	participant, err := s.GetActivityProgress(ctx, activityID, userID)
	if err != nil {
		return err
	}

	if participant == nil {
		return fmt.Errorf("participant not found")
	}

	// 检查进度是否有效
	if progress < 0 || progress > 100 {
		return fmt.Errorf("invalid progress value")
	}

	// 检查是否已完成
	if participant.Status == models.ParticipantStatusCompleted {
		return fmt.Errorf("activity already completed")
	}

	oldProgress := participant.Progress
	participant.UpdateProgress(progress)

	if err := s.participantRepo.Update(ctx, participant); err != nil {
		return fmt.Errorf("failed to update progress: %w", err)
	}

	// 如果刚完成活动，更新用户统计并处理奖励
	if oldProgress < 100 && progress >= 100 {
		if err := s.userService.IncrementActivityStats(ctx, userID, true); err != nil {
			fmt.Printf("Failed to update user completion stats: %v\n", err)
		}

		// 处理奖励
		if err := s.processActivityRewards(ctx, activityID, userID); err != nil {
			fmt.Printf("Failed to process rewards: %v\n", err)
		}
	}

	return nil
}

// PublishActivity 发布活动
func (s *activityService) PublishActivity(ctx context.Context, id string) error {
	activity, err := s.GetActivity(ctx, id)
	if err != nil {
		return err
	}

	if activity.Status != models.ActivityStatusDraft {
		return fmt.Errorf("only draft activities can be published")
	}

	objectID, _ := primitive.ObjectIDFromHex(id)
	return s.activityRepo.UpdateStatus(ctx, objectID, models.ActivityStatusActive)
}

// PauseActivity 暂停活动
func (s *activityService) PauseActivity(ctx context.Context, id string) error {
	activity, err := s.GetActivity(ctx, id)
	if err != nil {
		return err
	}

	if activity.Status != models.ActivityStatusActive {
		return fmt.Errorf("only active activities can be paused")
	}

	objectID, _ := primitive.ObjectIDFromHex(id)
	return s.activityRepo.UpdateStatus(ctx, objectID, models.ActivityStatusPaused)
}

// EndActivity 结束活动
func (s *activityService) EndActivity(ctx context.Context, id string) error {
	activity, err := s.GetActivity(ctx, id)
	if err != nil {
		return err
	}

	if activity.Status == models.ActivityStatusEnded {
		return fmt.Errorf("activity already ended")
	}

	objectID, _ := primitive.ObjectIDFromHex(id)
	return s.activityRepo.UpdateStatus(ctx, objectID, models.ActivityStatusEnded)
}

// GetActivityStats 获取活动统计
func (s *activityService) GetActivityStats(ctx context.Context, id string) (*ActivityStats, error) {
	activityObjectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid activity ID: %w", err)
	}

	// 获取参与者统计
	totalParticipants, err := s.participantRepo.CountByActivity(ctx, activityObjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total participants: %w", err)
	}

	activeParticipants, err := s.participantRepo.CountByActivityAndStatus(ctx, activityObjectID, models.ParticipantStatusActive)
	if err != nil {
		return nil, fmt.Errorf("failed to get active participants: %w", err)
	}

	completedParticipants, err := s.participantRepo.CountByActivityAndStatus(ctx, activityObjectID, models.ParticipantStatusCompleted)
	if err != nil {
		return nil, fmt.Errorf("failed to get completed participants: %w", err)
	}

	// 计算完成率
	var completionRate float64
	if totalParticipants > 0 {
		completionRate = float64(completedParticipants) / float64(totalParticipants) * 100
	}

	// 获取奖励统计
	totalRewards, claimedRewards, err := s.rewardService.GetActivityRewardStats(ctx, id)
	if err != nil {
		fmt.Printf("Failed to get reward stats: %v\n", err)
	}

	return &ActivityStats{
		TotalParticipants:     int(totalParticipants),
		ActiveParticipants:    int(activeParticipants),
		CompletedParticipants: int(completedParticipants),
		CompletionRate:        completionRate,
		TotalRewards:          totalRewards,
		ClaimedRewards:        claimedRewards,
	}, nil
}

// processActivityRewards 处理活动奖励
func (s *activityService) processActivityRewards(ctx context.Context, activityID, userID string) error {
	activity, err := s.GetActivity(ctx, activityID)
	if err != nil {
		return err
	}

	// 为用户创建奖励记录
	for _, reward := range activity.Rewards {
		userReward := models.NewUserReward(userID, activity.ID, reward.ID, reward.Type, reward.Amount)
		if err := s.rewardService.CreateUserReward(ctx, userReward); err != nil {
			fmt.Printf("Failed to create user reward: %v\n", err)
			continue
		}
	}

	return nil
}