// Package server - HTTP服务器实现
// Author: Activity Node Team
// Created: 2024

package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"activity-node/internal/config"
	"activity-node/internal/database"
	"activity-node/internal/handler"
	"activity-node/internal/repository"
	"activity-node/internal/router"
	"activity-node/internal/service"
)

// Server HTTP服务器结构
type Server struct {
	server   *http.Server
	router   *gin.Engine
	config   *config.Config
	mongoDB  *database.MongoDB
	redis    *database.Redis
}

// NewServer 创建新的服务器实例
func NewServer() *Server {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid config: %v", err)
	}

	// 连接MongoDB
	mongoDB, err := database.NewMongoDB(cfg.MongoDB)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// 创建索引
	if err := mongoDB.CreateIndexes(); err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	}

	// 连接Redis
	redis, err := database.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// 设置Gin模式
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	return &Server{
		config:  cfg,
		mongoDB: mongoDB,
		redis:   redis,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	// 初始化仓储层
	activityRepo := repository.NewActivityRepository(s.mongoDB, s.redis)
	participantRepo := repository.NewParticipantRepository(s.mongoDB, s.redis)
	userRepo := repository.NewUserRepository(s.mongoDB, s.redis)

	// 初始化服务层
	userService := service.NewUserService(userRepo)
	// 注意：这里需要实现RewardService，暂时传nil
	activityService := service.NewActivityService(activityRepo, participantRepo, userService, nil)

	// 初始化处理器
	activityHandler := handler.NewActivityHandler(activityService)
	userHandler := handler.NewUserHandler(userService, "your-jwt-secret-key")

	// 初始化路由
	router := router.NewRouter(activityHandler, userHandler, s.config)
	s.router = router.Setup()

	// 创建HTTP服务器
	s.server = &http.Server{
		Addr:         s.config.Server.Port,
		Handler:      s.router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}

	fmt.Printf("Server starting on port %s\n", s.config.Server.Port)
	return s.server.ListenAndServe()
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown() error {
	log.Println("Shutting down server...")

	// 关闭HTTP服务器
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	// 关闭数据库连接
	if s.mongoDB != nil {
		if err := s.mongoDB.Close(); err != nil {
			log.Printf("MongoDB close error: %v", err)
		}
	}

	if s.redis != nil {
		if err := s.redis.Close(); err != nil {
			log.Printf("Redis close error: %v", err)
		}
	}

	log.Println("Server shutdown complete")
	return nil
}