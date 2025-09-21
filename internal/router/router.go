// Package router - HTTP路由配置
// Author: Activity Node Team
// Created: 2024

package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"activity-node/internal/config"
	"activity-node/internal/handler"
	"activity-node/internal/middleware"
	"activity-node/internal/models"
)

// Router 路由管理器
type Router struct {
	engine          *gin.Engine
	activityHandler *handler.ActivityHandler
	userHandler     *handler.UserHandler
	config          *config.Config
}

// NewRouter 创建路由管理器
func NewRouter(
	activityHandler *handler.ActivityHandler,
	userHandler *handler.UserHandler,
	config *config.Config,
) *Router {
	return &Router{
		engine:          gin.New(),
		activityHandler: activityHandler,
		userHandler:     userHandler,
		config:          config,
	}
}

// Setup 设置路由
func (r *Router) Setup() *gin.Engine {
	// 全局中间件
	r.engine.Use(
		middleware.Logging(),
		middleware.ErrorHandler(),
		middleware.RequestID(),
		middleware.CORS(),
		middleware.Security(),
		middleware.Timeout(30*time.Second),
		middleware.RateLimit(100, time.Minute), // 每分钟100次请求
	)

	// 健康检查
	r.engine.GET("/health", r.healthCheck)
	r.engine.GET("/ping", r.ping)

	// API路由组
	api := r.engine.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			// 公开路由
			r.setupPublicRoutes(v1)

			// 需要认证的路由
			auth := v1.Group("", middleware.JWTAuth(r.getJWTSecret()))
			{
				r.setupAuthRoutes(auth)
			}

			// 管理员路由
			admin := v1.Group("/admin", middleware.JWTAuth(r.getJWTSecret()), middleware.RequireRole(models.UserRoleAdmin))
			{
				r.setupAdminRoutes(admin)
			}

			// 运营人员路由
			operator := v1.Group("/operator", middleware.JWTAuth(r.getJWTSecret()), middleware.RequireRole(models.UserRoleOperator))
			{
				r.setupOperatorRoutes(operator)
			}

			// 监控人员路由
			monitor := v1.Group("/monitor", middleware.JWTAuth(r.getJWTSecret()), middleware.RequireRole(models.UserRoleMonitor))
			{
				r.setupMonitorRoutes(monitor)
			}
		}
	}

	return r.engine
}

// setupPublicRoutes 设置公开路由
func (r *Router) setupPublicRoutes(rg *gin.RouterGroup) {
	// 用户认证
	rg.POST("/auth/login", r.userHandler.Login)
	rg.POST("/auth/register", r.userHandler.Register)
	rg.POST("/auth/refresh", r.userHandler.RefreshToken)

	// 公开活动信息
	rg.GET("/activities", middleware.Pagination(), r.activityHandler.ListActivities)
	rg.GET("/activities/active", r.activityHandler.GetActiveActivities)
	rg.GET("/activities/:id", r.activityHandler.GetActivity)
}

// setupAuthRoutes 设置需要认证的路由
func (r *Router) setupAuthRoutes(rg *gin.RouterGroup) {
	// 用户相关
	rg.GET("/user/profile", r.userHandler.GetProfile)
	rg.PUT("/user/profile", r.userHandler.UpdateProfile)
	rg.POST("/user/change-password", r.userHandler.ChangePassword)
	rg.POST("/auth/logout", r.userHandler.Logout)

	// 活动参与
	rg.POST("/activities/:id/join", r.activityHandler.JoinActivity)
	rg.GET("/activities/:id/progress", r.activityHandler.GetActivityProgress)
	rg.PUT("/activities/:id/progress", r.activityHandler.UpdateActivityProgress)

	// 用户活动历史
	rg.GET("/user/activities", middleware.Pagination(), r.userHandler.GetUserActivities)
	rg.GET("/user/rewards", middleware.Pagination(), r.userHandler.GetUserRewards)
	rg.POST("/rewards/:id/claim", r.userHandler.ClaimReward)
}

// setupAdminRoutes 设置管理员路由
func (r *Router) setupAdminRoutes(rg *gin.RouterGroup) {
	// 活动管理
	activities := rg.Group("/activities")
	{
		activities.POST("", r.activityHandler.CreateActivity)
		activities.PUT("/:id", r.activityHandler.UpdateActivity)
		activities.DELETE("/:id", r.activityHandler.DeleteActivity)
		activities.POST("/:id/publish", r.activityHandler.PublishActivity)
		activities.POST("/:id/pause", r.activityHandler.PauseActivity)
		activities.POST("/:id/end", r.activityHandler.EndActivity)
		activities.GET("/:id/stats", r.activityHandler.GetActivityStats)
		activities.GET("/:id/participants", middleware.Pagination(), r.activityHandler.GetActivityParticipants)
	}

	// 用户管理
	users := rg.Group("/users")
	{
		users.GET("", middleware.Pagination(), r.userHandler.ListUsers)
		users.GET("/:id", r.userHandler.GetUser)
		users.PUT("/:id", r.userHandler.UpdateUser)
		users.DELETE("/:id", r.userHandler.DeleteUser)
		users.POST("/:id/ban", r.userHandler.BanUser)
		users.POST("/:id/unban", r.userHandler.UnbanUser)
		users.POST("/:id/reset-password", r.userHandler.ResetPassword)
	}

	// 系统配置
	system := rg.Group("/system")
	{
		system.GET("/config", r.userHandler.GetSystemConfig)
		system.PUT("/config", r.userHandler.UpdateSystemConfig)
		system.GET("/stats", r.userHandler.GetSystemStats)
	}
}

// setupOperatorRoutes 设置运营人员路由
func (r *Router) setupOperatorRoutes(rg *gin.RouterGroup) {
	// 活动运营
	activities := rg.Group("/activities")
	{
		activities.GET("", middleware.Pagination(), r.activityHandler.ListActivities)
		activities.GET("/:id", r.activityHandler.GetActivity)
		activities.GET("/:id/stats", r.activityHandler.GetActivityStats)
		activities.GET("/:id/participants", middleware.Pagination(), r.activityHandler.GetActivityParticipants)
		activities.POST("/:id/pause", r.activityHandler.PauseActivity)
		activities.POST("/:id/end", r.activityHandler.EndActivity)
	}

	// 用户查看
	users := rg.Group("/users")
	{
		users.GET("", middleware.Pagination(), r.userHandler.ListUsers)
		users.GET("/:id", r.userHandler.GetUser)
	}

	// 数据分析
	analytics := rg.Group("/analytics")
	{
		analytics.GET("/dashboard", r.userHandler.GetDashboard)
		analytics.GET("/activities/:id", r.userHandler.GetActivityAnalytics)
		analytics.GET("/users/:id", r.userHandler.GetUserAnalytics)
	}
}

// setupMonitorRoutes 设置监控人员路由
func (r *Router) setupMonitorRoutes(rg *gin.RouterGroup) {
	// 系统监控
	system := rg.Group("/system")
	{
		system.GET("/health", r.userHandler.GetSystemHealth)
		system.GET("/metrics", r.userHandler.GetSystemMetrics)
		system.GET("/alerts", middleware.Pagination(), r.userHandler.GetSystemAlerts)
		system.POST("/alerts/:id/resolve", r.userHandler.ResolveAlert)
	}

	// 节点监控
	nodes := rg.Group("/nodes")
	{
		nodes.GET("", r.userHandler.GetNodes)
		nodes.GET("/:id", r.userHandler.GetNode)
		nodes.GET("/:id/metrics", r.userHandler.GetNodeMetrics)
	}

	// 日志查看
	logs := rg.Group("/logs")
	{
		logs.GET("", middleware.Pagination(), r.userHandler.GetLogs)
		logs.GET("/search", middleware.Pagination(), r.userHandler.SearchLogs)
	}
}

// healthCheck 健康检查
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
		"service":   "activity-node",
	})
}

// ping 简单ping
func (r *Router) ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
		"time":    time.Now().Unix(),
	})
}

// getJWTSecret 获取JWT密钥
func (r *Router) getJWTSecret() string {
	// 从环境变量或配置中获取JWT密钥
	// 这里使用默认值，实际应该从配置中获取
	return "your-jwt-secret-key"
}

// GetEngine 获取Gin引擎
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}