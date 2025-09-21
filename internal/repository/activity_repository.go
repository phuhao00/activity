// Package repository - 活动数据仓储层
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

// ActivityRepository 活动仓储接口
type ActivityRepository interface {
	Create(ctx context.Context, activity *models.Activity) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Activity, error)
	Update(ctx context.Context, activity *models.Activity) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	List(ctx context.Context, filter ActivityFilter, page, pageSize int) ([]*models.Activity, int64, error)
	GetActiveActivities(ctx context.Context) ([]*models.Activity, error)
	GetByType(ctx context.Context, activityType models.ActivityType) ([]*models.Activity, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.ActivityStatus) error
}

// ActivityFilter 活动过滤器
type ActivityFilter struct {
	Type      models.ActivityType   `json:"type"`
	Status    models.ActivityStatus `json:"status"`
	StartTime int64                 `json:"start_time"`
	EndTime   int64                 `json:"end_time"`
	Keyword   string                `json:"keyword"`
}

// activityRepository 活动仓储实现
type activityRepository struct {
	mongoDB    *database.MongoDB
	redis      *database.Redis
	collection *mongo.Collection
}

// NewActivityRepository 创建活动仓储实例
func NewActivityRepository(mongoDB *database.MongoDB, redis *database.Redis) ActivityRepository {
	return &activityRepository{
		mongoDB:    mongoDB,
		redis:      redis,
		collection: mongoDB.GetCollection("activities"),
	}
}

// Create 创建活动
func (r *activityRepository) Create(ctx context.Context, activity *models.Activity) error {
	activity.CreatedAt = time.Now().Unix()
	activity.UpdatedAt = activity.CreatedAt

	result, err := r.collection.InsertOne(ctx, activity)
	if err != nil {
		return fmt.Errorf("failed to create activity: %w", err)
	}

	activity.ID = result.InsertedID.(primitive.ObjectID)

	// 缓存活动信息
	if err := r.cacheActivity(ctx, activity); err != nil {
		// 缓存失败不影响主要操作，只记录日志
		fmt.Printf("Failed to cache activity: %v\n", err)
	}

	return nil
}

// GetByID 根据ID获取活动
func (r *activityRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Activity, error) {
	// 先尝试从缓存获取
	if activity, err := r.getActivityFromCache(ctx, id); err == nil && activity != nil {
		return activity, nil
	}

	// 从数据库获取
	var activity models.Activity
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&activity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("activity not found")
		}
		return nil, fmt.Errorf("failed to get activity: %w", err)
	}

	// 缓存活动信息
	if err := r.cacheActivity(ctx, &activity); err != nil {
		fmt.Printf("Failed to cache activity: %v\n", err)
	}

	return &activity, nil
}

// Update 更新活动
func (r *activityRepository) Update(ctx context.Context, activity *models.Activity) error {
	activity.UpdatedAt = time.Now().Unix()

	filter := bson.M{"_id": activity.ID}
	update := bson.M{"$set": activity}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update activity: %w", err)
	}

	// 更新缓存
	if err := r.cacheActivity(ctx, activity); err != nil {
		fmt.Printf("Failed to update activity cache: %v\n", err)
	}

	return nil
}

// Delete 删除活动
func (r *activityRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete activity: %w", err)
	}

	// 删除缓存
	cacheKey := fmt.Sprintf("activity:cache:%s", id.Hex())
	if err := r.redis.Del(ctx, cacheKey); err != nil {
		fmt.Printf("Failed to delete activity cache: %v\n", err)
	}

	return nil
}

// List 获取活动列表
func (r *activityRepository) List(ctx context.Context, filter ActivityFilter, page, pageSize int) ([]*models.Activity, int64, error) {
	// 构建查询条件
	query := bson.M{}

	if filter.Type != "" {
		query["type"] = filter.Type
	}
	if filter.Status != "" {
		query["status"] = filter.Status
	}
	if filter.StartTime > 0 {
		query["start_time"] = bson.M{"$gte": filter.StartTime}
	}
	if filter.EndTime > 0 {
		query["end_time"] = bson.M{"$lte": filter.EndTime}
	}
	if filter.Keyword != "" {
		query["name"] = bson.M{"$regex": filter.Keyword, "$options": "i"}
	}

	// 计算总数
	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count activities: %w", err)
	}

	// 分页查询
	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize)).
		SetSort(bson.M{"created_at": -1})

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find activities: %w", err)
	}
	defer cursor.Close(ctx)

	var activities []*models.Activity
	for cursor.Next(ctx) {
		var activity models.Activity
		if err := cursor.Decode(&activity); err != nil {
			return nil, 0, fmt.Errorf("failed to decode activity: %w", err)
		}
		activities = append(activities, &activity)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return activities, total, nil
}

// GetActiveActivities 获取活跃的活动
func (r *activityRepository) GetActiveActivities(ctx context.Context) ([]*models.Activity, error) {
	now := time.Now().Unix()
	query := bson.M{
		"status":     models.ActivityStatusActive,
		"start_time": bson.M{"$lte": now},
		"end_time":   bson.M{"$gte": now},
	}

	cursor, err := r.collection.Find(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to find active activities: %w", err)
	}
	defer cursor.Close(ctx)

	var activities []*models.Activity
	for cursor.Next(ctx) {
		var activity models.Activity
		if err := cursor.Decode(&activity); err != nil {
			return nil, fmt.Errorf("failed to decode activity: %w", err)
		}
		activities = append(activities, &activity)
	}

	return activities, nil
}

// GetByType 根据类型获取活动
func (r *activityRepository) GetByType(ctx context.Context, activityType models.ActivityType) ([]*models.Activity, error) {
	query := bson.M{"type": activityType}

	cursor, err := r.collection.Find(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to find activities by type: %w", err)
	}
	defer cursor.Close(ctx)

	var activities []*models.Activity
	for cursor.Next(ctx) {
		var activity models.Activity
		if err := cursor.Decode(&activity); err != nil {
			return nil, fmt.Errorf("failed to decode activity: %w", err)
		}
		activities = append(activities, &activity)
	}

	return activities, nil
}

// UpdateStatus 更新活动状态
func (r *activityRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.ActivityStatus) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now().Unix(),
		},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update activity status: %w", err)
	}

	// 更新缓存中的状态
	cacheKey := fmt.Sprintf("activity:cache:%s", id.Hex())
	if err := r.redis.HSet(ctx, cacheKey, "status", string(status)); err != nil {
		fmt.Printf("Failed to update activity status in cache: %v\n", err)
	}

	return nil
}

// cacheActivity 缓存活动信息
func (r *activityRepository) cacheActivity(ctx context.Context, activity *models.Activity) error {
	cacheKey := fmt.Sprintf("activity:cache:%s", activity.ID.Hex())
	
	// 缓存基本信息
	fields := map[string]interface{}{
		"name":       activity.Name,
		"type":       string(activity.Type),
		"status":     string(activity.Status),
		"start_time": activity.StartTime,
		"end_time":   activity.EndTime,
		"updated_at": activity.UpdatedAt,
	}

	if err := r.redis.HSet(ctx, cacheKey, fields); err != nil {
		return err
	}

	// 设置过期时间为1小时
	return r.redis.Expire(ctx, cacheKey, time.Hour)
}

// getActivityFromCache 从缓存获取活动信息
func (r *activityRepository) getActivityFromCache(ctx context.Context, id primitive.ObjectID) (*models.Activity, error) {
	cacheKey := fmt.Sprintf("activity:cache:%s", id.Hex())
	
	fields, err := r.redis.HGetAll(ctx, cacheKey)
	if err != nil || len(fields) == 0 {
		return nil, err
	}

	// 这里只返回基本信息，完整信息还是需要从数据库获取
	// 缓存主要用于快速检查活动是否存在和基本状态
	return nil, fmt.Errorf("cache hit but need full data from database")
}