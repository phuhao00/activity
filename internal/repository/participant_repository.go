// Package repository - 活动参与者数据仓储层
// Author: Activity Node Team
// Created: 2024

package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"activity-node/internal/database"
	"activity-node/internal/models"
)

// ParticipantRepository 参与者仓储接口
type ParticipantRepository interface {
	Create(ctx context.Context, participant *models.ActivityParticipant) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.ActivityParticipant, error)
	GetByActivityAndUser(ctx context.Context, activityID primitive.ObjectID, userID string) (*models.ActivityParticipant, error)
	Update(ctx context.Context, participant *models.ActivityParticipant) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	ListByActivity(ctx context.Context, activityID primitive.ObjectID, page, pageSize int) ([]*models.ActivityParticipant, int64, error)
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.ActivityParticipant, int64, error)
	CountByActivity(ctx context.Context, activityID primitive.ObjectID) (int64, error)
	CountByActivityAndStatus(ctx context.Context, activityID primitive.ObjectID, status models.ParticipantStatus) (int64, error)
	GetLeaderboard(ctx context.Context, activityID primitive.ObjectID, limit int) ([]*models.ActivityParticipant, error)
}

// participantRepository 参与者仓储实现
type participantRepository struct {
	mongoDB    *database.MongoDB
	redis      *database.Redis
	collection *mongo.Collection
}

// NewParticipantRepository 创建参与者仓储实例
func NewParticipantRepository(mongoDB *database.MongoDB, redis *database.Redis) ParticipantRepository {
	return &participantRepository{
		mongoDB:    mongoDB,
		redis:      redis,
		collection: mongoDB.GetCollection("activity_participants"),
	}
}

// Create 创建参与者记录
func (r *participantRepository) Create(ctx context.Context, participant *models.ActivityParticipant) error {
	participant.JoinedAt = time.Now().Unix()
	participant.UpdatedAt = participant.JoinedAt

	result, err := r.collection.InsertOne(ctx, participant)
	if err != nil {
		return fmt.Errorf("failed to create participant: %w", err)
	}

	participant.ID = result.InsertedID.(primitive.ObjectID)

	// 缓存用户活动进度
	if err := r.cacheUserProgress(ctx, participant); err != nil {
		fmt.Printf("Failed to cache user progress: %v\n", err)
	}

	// 更新活动参与计数
	if err := r.incrementParticipantCount(ctx, participant.ActivityID); err != nil {
		fmt.Printf("Failed to update participant count: %v\n", err)
	}

	return nil
}

// GetByID 根据ID获取参与者
func (r *participantRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.ActivityParticipant, error) {
	var participant models.ActivityParticipant
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&participant)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("participant not found")
		}
		return nil, fmt.Errorf("failed to get participant: %w", err)
	}

	return &participant, nil
}

// GetByActivityAndUser 根据活动和用户获取参与者
func (r *participantRepository) GetByActivityAndUser(ctx context.Context, activityID primitive.ObjectID, userID string) (*models.ActivityParticipant, error) {
	// 先尝试从缓存获取
	if participant, err := r.getUserProgressFromCache(ctx, activityID, userID); err == nil && participant != nil {
		return participant, nil
	}

	// 从数据库获取
	var participant models.ActivityParticipant
	filter := bson.M{
		"activity_id": activityID,
		"user_id":     userID,
	}

	err := r.collection.FindOne(ctx, filter).Decode(&participant)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // 返回nil表示未找到，不是错误
		}
		return nil, fmt.Errorf("failed to get participant: %w", err)
	}

	// 缓存结果
	if err := r.cacheUserProgress(ctx, &participant); err != nil {
		fmt.Printf("Failed to cache user progress: %v\n", err)
	}

	return &participant, nil
}

// Update 更新参与者
func (r *participantRepository) Update(ctx context.Context, participant *models.ActivityParticipant) error {
	participant.UpdatedAt = time.Now().Unix()

	filter := bson.M{"_id": participant.ID}
	update := bson.M{"$set": participant}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update participant: %w", err)
	}

	// 更新缓存
	if err := r.cacheUserProgress(ctx, participant); err != nil {
		fmt.Printf("Failed to update user progress cache: %v\n", err)
	}

	// 如果进度达到100%，更新排行榜
	if participant.Progress >= 100 {
		if err := r.updateLeaderboard(ctx, participant); err != nil {
			fmt.Printf("Failed to update leaderboard: %v\n", err)
		}
	}

	return nil
}

// Delete 删除参与者
func (r *participantRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	// 先获取参与者信息
	participant, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	filter := bson.M{"_id": id}
	_, err = r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete participant: %w", err)
	}

	// 删除缓存
	progressKey := fmt.Sprintf("user:activity:%s:%s", participant.UserID, participant.ActivityID.Hex())
	if err := r.redis.Del(ctx, progressKey); err != nil {
		fmt.Printf("Failed to delete user progress cache: %v\n", err)
	}

	// 减少参与计数
	if err := r.decrementParticipantCount(ctx, participant.ActivityID); err != nil {
		fmt.Printf("Failed to update participant count: %v\n", err)
	}

	return nil
}

// ListByActivity 根据活动获取参与者列表
func (r *participantRepository) ListByActivity(ctx context.Context, activityID primitive.ObjectID, page, pageSize int) ([]*models.ActivityParticipant, int64, error) {
	filter := bson.M{"activity_id": activityID}

	// 计算总数
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count participants: %w", err)
	}

	// 分页查询
	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize)).
		SetSort(bson.M{"joined_at": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find participants: %w", err)
	}
	defer cursor.Close(ctx)

	var participants []*models.ActivityParticipant
	for cursor.Next(ctx) {
		var participant models.ActivityParticipant
		if err := cursor.Decode(&participant); err != nil {
			return nil, 0, fmt.Errorf("failed to decode participant: %w", err)
		}
		participants = append(participants, &participant)
	}

	return participants, total, nil
}

// ListByUser 根据用户获取参与者列表
func (r *participantRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.ActivityParticipant, int64, error) {
	filter := bson.M{"user_id": userID}

	// 计算总数
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count user participants: %w", err)
	}

	// 分页查询
	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize)).
		SetSort(bson.M{"joined_at": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find user participants: %w", err)
	}
	defer cursor.Close(ctx)

	var participants []*models.ActivityParticipant
	for cursor.Next(ctx) {
		var participant models.ActivityParticipant
		if err := cursor.Decode(&participant); err != nil {
			return nil, 0, fmt.Errorf("failed to decode participant: %w", err)
		}
		participants = append(participants, &participant)
	}

	return participants, total, nil
}

// CountByActivity 统计活动参与者数量
func (r *participantRepository) CountByActivity(ctx context.Context, activityID primitive.ObjectID) (int64, error) {
	// 先尝试从缓存获取
	countKey := fmt.Sprintf("activity:participant_count:%s", activityID.Hex())
	if countStr, err := r.redis.Get(ctx, countKey); err == nil {
		if count, err := r.redis.Incr(ctx, countKey); err == nil {
			// 重置为原值
			r.redis.Decr(ctx, countKey)
			return count - 1, nil
		}
		_ = countStr // 避免未使用变量警告
	}

	// 从数据库获取
	filter := bson.M{"activity_id": activityID}
	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count participants: %w", err)
	}

	// 缓存结果
	if err := r.redis.Set(ctx, countKey, count, 24*time.Hour); err != nil {
		fmt.Printf("Failed to cache participant count: %v\n", err)
	}

	return count, nil
}

// CountByActivityAndStatus 根据活动和状态统计参与者数量
func (r *participantRepository) CountByActivityAndStatus(ctx context.Context, activityID primitive.ObjectID, status models.ParticipantStatus) (int64, error) {
	filter := bson.M{
		"activity_id": activityID,
		"status":      status,
	}

	return r.collection.CountDocuments(ctx, filter)
}

// GetLeaderboard 获取活动排行榜
func (r *participantRepository) GetLeaderboard(ctx context.Context, activityID primitive.ObjectID, limit int) ([]*models.ActivityParticipant, error) {
	// 先尝试从Redis获取排行榜
	leaderboardKey := fmt.Sprintf("activity:leaderboard:%s", activityID.Hex())
	leaderboard, err := r.redis.ZRangeWithScores(ctx, leaderboardKey, 0, int64(limit-1))
	if err == nil && len(leaderboard) > 0 {
		// 从缓存构建结果
		var participants []*models.ActivityParticipant
		for _, member := range leaderboard {
			userID := member.Member.(string)
			progress := int(member.Score)
			
			// 获取完整的参与者信息
			if participant, err := r.GetByActivityAndUser(ctx, activityID, userID); err == nil && participant != nil {
				participant.Progress = progress
				participants = append(participants, participant)
			}
		}
		if len(participants) > 0 {
			return participants, nil
		}
	}

	// 从数据库获取排行榜
	filter := bson.M{"activity_id": activityID}
	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.M{"progress": -1, "updated_at": 1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get leaderboard: %w", err)
	}
	defer cursor.Close(ctx)

	var participants []*models.ActivityParticipant
	for cursor.Next(ctx) {
		var participant models.ActivityParticipant
		if err := cursor.Decode(&participant); err != nil {
			return nil, fmt.Errorf("failed to decode participant: %w", err)
		}
		participants = append(participants, &participant)
	}

	return participants, nil
}

// cacheUserProgress 缓存用户活动进度
func (r *participantRepository) cacheUserProgress(ctx context.Context, participant *models.ActivityParticipant) error {
	progressKey := fmt.Sprintf("user:activity:%s:%s", participant.UserID, participant.ActivityID.Hex())
	
	fields := map[string]interface{}{
		"progress":     participant.Progress,
		"status":       string(participant.Status),
		"last_update": participant.UpdatedAt,
	}

	if err := r.redis.HSet(ctx, progressKey, fields); err != nil {
		return err
	}

	// 设置过期时间为24小时
	return r.redis.Expire(ctx, progressKey, 24*time.Hour)
}

// getUserProgressFromCache 从缓存获取用户活动进度
func (r *participantRepository) getUserProgressFromCache(ctx context.Context, activityID primitive.ObjectID, userID string) (*models.ActivityParticipant, error) {
	progressKey := fmt.Sprintf("user:activity:%s:%s", userID, activityID.Hex())
	
	fields, err := r.redis.HGetAll(ctx, progressKey)
	if err != nil || len(fields) == 0 {
		return nil, err
	}

	// 这里只返回基本信息，完整信息还是需要从数据库获取
	return nil, fmt.Errorf("cache hit but need full data from database")
}

// incrementParticipantCount 增加参与者计数
func (r *participantRepository) incrementParticipantCount(ctx context.Context, activityID primitive.ObjectID) error {
	countKey := fmt.Sprintf("activity:participant_count:%s", activityID.Hex())
	_, err := r.redis.Incr(ctx, countKey)
	if err != nil {
		return err
	}

	// 设置过期时间
	return r.redis.Expire(ctx, countKey, 24*time.Hour)
}

// decrementParticipantCount 减少参与者计数
func (r *participantRepository) decrementParticipantCount(ctx context.Context, activityID primitive.ObjectID) error {
	countKey := fmt.Sprintf("activity:participant_count:%s", activityID.Hex())
	_, err := r.redis.Decr(ctx, countKey)
	return err
}

// updateLeaderboard 更新排行榜
func (r *participantRepository) updateLeaderboard(ctx context.Context, participant *models.ActivityParticipant) error {
	leaderboardKey := fmt.Sprintf("activity:leaderboard:%s", participant.ActivityID.Hex())
	
	// 添加到排行榜
	members := []redis.Z{
		{
			Score:  float64(participant.Progress),
			Member: participant.UserID,
		},
	}

	if err := r.redis.ZAdd(ctx, leaderboardKey, members...); err != nil {
		return err
	}

	// 设置过期时间
	return r.redis.Expire(ctx, leaderboardKey, 24*time.Hour)
}