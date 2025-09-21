// Package models - 活动数据模型
// Author: Activity Node Team
// Created: 2024

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ActivityType 活动类型
type ActivityType string

const (
	ActivityTypeDaily   ActivityType = "daily"   // 每日活动
	ActivityTypeWeekly  ActivityType = "weekly"  // 每周活动
	ActivityTypeEvent   ActivityType = "event"   // 事件活动
	ActivityTypeLimited ActivityType = "limited" // 限时活动
)

// ActivityStatus 活动状态
type ActivityStatus string

const (
	ActivityStatusDraft  ActivityStatus = "draft"  // 草稿
	ActivityStatusActive ActivityStatus = "active" // 活跃
	ActivityStatusPaused ActivityStatus = "paused" // 暂停
	ActivityStatusEnded  ActivityStatus = "ended"  // 结束
)

// Activity 活动模型
type Activity struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name" validate:"required,max=100"`
	Type      ActivityType       `bson:"type" json:"type" validate:"required"`
	StartTime int64              `bson:"start_time" json:"start_time" validate:"required"`
	EndTime   int64              `bson:"end_time" json:"end_time" validate:"required"`
	Rules     ActivityRules      `bson:"rules" json:"rules"`
	Rewards   []ActivityReward   `bson:"rewards" json:"rewards"`
	Status    ActivityStatus     `bson:"status" json:"status" validate:"required"`
	CreatedAt int64              `bson:"created_at" json:"created_at"`
	UpdatedAt int64              `bson:"updated_at" json:"updated_at"`
}

// ActivityRules 活动规则
type ActivityRules struct {
	MaxParticipants     int                    `bson:"max_participants" json:"max_participants"`
	CompletionCondition string                 `bson:"completion_condition" json:"completion_condition"`
	LevelRequirement    int                    `bson:"level_requirement" json:"level_requirement"`
	CustomRules         map[string]interface{} `bson:"custom_rules" json:"custom_rules"`
}

// ActivityReward 活动奖励
type ActivityReward struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Type      string             `bson:"type" json:"type" validate:"required"`
	Amount    int                `bson:"amount" json:"amount" validate:"required"`
	Condition string             `bson:"condition" json:"condition"`
	CreatedAt int64              `bson:"created_at" json:"created_at"`
}

// ParticipantStatus 参与者状态
type ParticipantStatus string

const (
	ParticipantStatusActive    ParticipantStatus = "active"    // 活跃
	ParticipantStatusCompleted ParticipantStatus = "completed" // 完成
	ParticipantStatusFailed    ParticipantStatus = "failed"    // 失败
)

// ActivityParticipant 活动参与者
type ActivityParticipant struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ActivityID primitive.ObjectID `bson:"activity_id" json:"activity_id" validate:"required"`
	UserID     string             `bson:"user_id" json:"user_id" validate:"required"`
	Progress   int                `bson:"progress" json:"progress" validate:"min=0,max=100"`
	Status     ParticipantStatus  `bson:"status" json:"status" validate:"required"`
	JoinedAt   int64              `bson:"joined_at" json:"joined_at"`
	UpdatedAt  int64              `bson:"updated_at" json:"updated_at"`
}

// RewardStatus 奖励状态
type RewardStatus string

const (
	RewardStatusPending RewardStatus = "pending" // 待领取
	RewardStatusClaimed RewardStatus = "claimed" // 已领取
	RewardStatusExpired RewardStatus = "expired" // 已过期
)

// UserReward 用户奖励
type UserReward struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     string             `bson:"user_id" json:"user_id" validate:"required"`
	ActivityID primitive.ObjectID `bson:"activity_id" json:"activity_id" validate:"required"`
	RewardID   primitive.ObjectID `bson:"reward_id" json:"reward_id" validate:"required"`
	RewardType string             `bson:"reward_type" json:"reward_type" validate:"required"`
	Amount     int                `bson:"amount" json:"amount" validate:"required"`
	Status     RewardStatus       `bson:"status" json:"status" validate:"required"`
	ClaimedAt  int64              `bson:"claimed_at" json:"claimed_at"`
}

// NewActivity 创建新活动
func NewActivity(name string, activityType ActivityType, startTime, endTime int64) *Activity {
	now := time.Now().Unix()
	return &Activity{
		ID:        primitive.NewObjectID(),
		Name:      name,
		Type:      activityType,
		StartTime: startTime,
		EndTime:   endTime,
		Status:    ActivityStatusDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// IsActive 检查活动是否活跃
func (a *Activity) IsActive() bool {
	now := time.Now().Unix()
	return a.Status == ActivityStatusActive && now >= a.StartTime && now <= a.EndTime
}

// CanParticipate 检查是否可以参与
func (a *Activity) CanParticipate(userLevel int, currentParticipants int) bool {
	if !a.IsActive() {
		return false
	}
	if a.Rules.LevelRequirement > 0 && userLevel < a.Rules.LevelRequirement {
		return false
	}
	if a.Rules.MaxParticipants > 0 && currentParticipants >= a.Rules.MaxParticipants {
		return false
	}
	return true
}

// NewActivityParticipant 创建新的活动参与者
func NewActivityParticipant(activityID primitive.ObjectID, userID string) *ActivityParticipant {
	now := time.Now().Unix()
	return &ActivityParticipant{
		ID:         primitive.NewObjectID(),
		ActivityID: activityID,
		UserID:     userID,
		Progress:   0,
		Status:     ParticipantStatusActive,
		JoinedAt:   now,
		UpdatedAt:  now,
	}
}

// UpdateProgress 更新进度
func (ap *ActivityParticipant) UpdateProgress(progress int) {
	ap.Progress = progress
	ap.UpdatedAt = time.Now().Unix()
	if progress >= 100 {
		ap.Status = ParticipantStatusCompleted
	}
}

// NewUserReward 创建新的用户奖励
func NewUserReward(userID string, activityID, rewardID primitive.ObjectID, rewardType string, amount int) *UserReward {
	return &UserReward{
		ID:         primitive.NewObjectID(),
		UserID:     userID,
		ActivityID: activityID,
		RewardID:   rewardID,
		RewardType: rewardType,
		Amount:     amount,
		Status:     RewardStatusPending,
	}
}

// Claim 领取奖励
func (ur *UserReward) Claim() {
	ur.Status = RewardStatusClaimed
	ur.ClaimedAt = time.Now().Unix()
}