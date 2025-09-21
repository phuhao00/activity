// Package database - MongoDB数据库连接管理
// Author: Activity Node Team
// Created: 2024

package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"activity-node/internal/config"
)

// MongoDB MongoDB连接管理器
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	config   config.MongoDBConfig
}

// NewMongoDB 创建新的MongoDB连接
func NewMongoDB(cfg config.MongoDBConfig) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()

	// 设置连接选项
	clientOptions := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(uint64(cfg.PoolSize)).
		SetMinPoolSize(5).
		SetMaxConnIdleTime(30 * time.Minute).
		SetServerSelectionTimeout(5 * time.Second)

	// 连接MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// 测试连接
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database)

	return &MongoDB{
		client:   client,
		database: database,
		config:   cfg,
	}, nil
}

// GetDatabase 获取数据库实例
func (m *MongoDB) GetDatabase() *mongo.Database {
	return m.database
}

// GetClient 获取客户端实例
func (m *MongoDB) GetClient() *mongo.Client {
	return m.client
}

// GetCollection 获取集合
func (m *MongoDB) GetCollection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

// Close 关闭连接
func (m *MongoDB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}

// Ping 测试连接
func (m *MongoDB) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Ping(ctx, readpref.Primary())
}

// CreateIndexes 创建索引
func (m *MongoDB) CreateIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 活动表索引
	activityCollection := m.GetCollection("activities")
	activityIndexes := []mongo.IndexModel{
		{
			Keys: map[string]interface{}{
				"type":   1,
				"status": 1,
			},
		},
		{
			Keys: map[string]interface{}{
				"start_time": 1,
				"end_time":   1,
			},
		},
		{
			Keys: map[string]interface{}{
				"status":     1,
				"created_at": -1,
			},
		},
	}

	if _, err := activityCollection.Indexes().CreateMany(ctx, activityIndexes); err != nil {
		return fmt.Errorf("failed to create activity indexes: %w", err)
	}

	// 活动参与者表索引
	participantCollection := m.GetCollection("activity_participants")
	participantIndexes := []mongo.IndexModel{
		{
			Keys: map[string]interface{}{
				"activity_id": 1,
				"user_id":     1,
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]interface{}{
				"user_id": 1,
				"status":  1,
			},
		},
		{
			Keys: map[string]interface{}{
				"activity_id": 1,
				"joined_at":   -1,
			},
		},
	}

	if _, err := participantCollection.Indexes().CreateMany(ctx, participantIndexes); err != nil {
		return fmt.Errorf("failed to create participant indexes: %w", err)
	}

	// 用户表索引
	userCollection := m.GetCollection("users")
	userIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]interface{}{"username": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    map[string]interface{}{"email": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]interface{}{"last_login": -1},
		},
	}

	if _, err := userCollection.Indexes().CreateMany(ctx, userIndexes); err != nil {
		return fmt.Errorf("failed to create user indexes: %w", err)
	}

	return nil
}