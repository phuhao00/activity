// Package monitoring - 监控指标系统
// Author: Activity Node Team
// Created: 2024

package monitoring

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsCollector 指标收集器
type MetricsCollector struct {
	// HTTP指标
	httpRequestsTotal     *prometheus.CounterVec
	httpRequestDuration   *prometheus.HistogramVec
	httpRequestsInFlight  *prometheus.GaugeVec

	// 业务指标
	activeUsers           prometheus.Gauge
	activeActivities      prometheus.Gauge
	totalParticipants     prometheus.Gauge
	rewardsDistributed    prometheus.Counter

	// 系统指标
	goRoutines            prometheus.Gauge
	memoryUsage           prometheus.Gauge
	cpuUsage              prometheus.Gauge
	databaseConnections   prometheus.Gauge
	redisConnections      prometheus.Gauge

	// 错误指标
	errorsTotal           *prometheus.CounterVec
	panicsTotal           prometheus.Counter

	// 自定义指标
	customMetrics         map[string]prometheus.Collector
	mu                    sync.RWMutex
}

// NewMetricsCollector 创建新的指标收集器
func NewMetricsCollector() *MetricsCollector {
	mc := &MetricsCollector{
		// HTTP指标
		httpRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status_code"},
		),
		httpRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		httpRequestsInFlight: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "Number of HTTP requests currently being processed",
			},
			[]string{"method", "endpoint"},
		),

		// 业务指标
		activeUsers: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_users_total",
				Help: "Number of active users",
			},
		),
		activeActivities: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_activities_total",
				Help: "Number of active activities",
			},
		),
		totalParticipants: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "total_participants",
				Help: "Total number of activity participants",
			},
		),
		rewardsDistributed: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "rewards_distributed_total",
				Help: "Total number of rewards distributed",
			},
		),

		// 系统指标
		goRoutines: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "go_routines",
				Help: "Number of goroutines",
			},
		),
		memoryUsage: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "memory_usage_bytes",
				Help: "Memory usage in bytes",
			},
		),
		cpuUsage: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "cpu_usage_percent",
				Help: "CPU usage percentage",
			},
		),
		databaseConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "database_connections",
				Help: "Number of database connections",
			},
		),
		redisConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "redis_connections",
				Help: "Number of Redis connections",
			},
		),

		// 错误指标
		errorsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "errors_total",
				Help: "Total number of errors",
			},
			[]string{"type", "component"},
		),
		panicsTotal: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "panics_total",
				Help: "Total number of panics",
			},
		),

		customMetrics: make(map[string]prometheus.Collector),
	}

	// 注册所有指标
	mc.registerMetrics()

	return mc
}

// registerMetrics 注册所有指标
func (mc *MetricsCollector) registerMetrics() {
	prometheus.MustRegister(
		mc.httpRequestsTotal,
		mc.httpRequestDuration,
		mc.httpRequestsInFlight,
		mc.activeUsers,
		mc.activeActivities,
		mc.totalParticipants,
		mc.rewardsDistributed,
		mc.goRoutines,
		mc.memoryUsage,
		mc.cpuUsage,
		mc.databaseConnections,
		mc.redisConnections,
		mc.errorsTotal,
		mc.panicsTotal,
	)
}

// PrometheusMiddleware Prometheus监控中间件
func (mc *MetricsCollector) PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = c.Request.URL.Path
		}

		// 增加正在处理的请求数
		mc.httpRequestsInFlight.WithLabelValues(method, endpoint).Inc()
		defer mc.httpRequestsInFlight.WithLabelValues(method, endpoint).Dec()

		// 处理请求
		c.Next()

		// 记录指标
		duration := time.Since(start).Seconds()
		statusCode := fmt.Sprintf("%d", c.Writer.Status())

		mc.httpRequestsTotal.WithLabelValues(method, endpoint, statusCode).Inc()
		mc.httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
	}
}

// 业务指标方法

// IncrementActiveUsers 增加活跃用户数
func (mc *MetricsCollector) IncrementActiveUsers(count float64) {
	mc.activeUsers.Add(count)
}

// SetActiveUsers 设置活跃用户数
func (mc *MetricsCollector) SetActiveUsers(count float64) {
	mc.activeUsers.Set(count)
}

// IncrementActiveActivities 增加活跃活动数
func (mc *MetricsCollector) IncrementActiveActivities(count float64) {
	mc.activeActivities.Add(count)
}

// SetActiveActivities 设置活跃活动数
func (mc *MetricsCollector) SetActiveActivities(count float64) {
	mc.activeActivities.Set(count)
}

// IncrementTotalParticipants 增加总参与者数
func (mc *MetricsCollector) IncrementTotalParticipants(count float64) {
	mc.totalParticipants.Add(count)
}

// SetTotalParticipants 设置总参与者数
func (mc *MetricsCollector) SetTotalParticipants(count float64) {
	mc.totalParticipants.Set(count)
}

// IncrementRewardsDistributed 增加分发奖励数
func (mc *MetricsCollector) IncrementRewardsDistributed() {
	mc.rewardsDistributed.Inc()
}

// 系统指标方法

// UpdateSystemMetrics 更新系统指标
func (mc *MetricsCollector) UpdateSystemMetrics() {
	// 更新Goroutine数量
	mc.goRoutines.Set(float64(runtime.NumGoroutine()))

	// 更新内存使用情况
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mc.memoryUsage.Set(float64(m.Alloc))
}

// SetDatabaseConnections 设置数据库连接数
func (mc *MetricsCollector) SetDatabaseConnections(count float64) {
	mc.databaseConnections.Set(count)
}

// SetRedisConnections 设置Redis连接数
func (mc *MetricsCollector) SetRedisConnections(count float64) {
	mc.redisConnections.Set(count)
}

// SetCPUUsage 设置CPU使用率
func (mc *MetricsCollector) SetCPUUsage(usage float64) {
	mc.cpuUsage.Set(usage)
}

// 错误指标方法

// IncrementError 增加错误计数
func (mc *MetricsCollector) IncrementError(errorType, component string) {
	mc.errorsTotal.WithLabelValues(errorType, component).Inc()
}

// IncrementPanic 增加panic计数
func (mc *MetricsCollector) IncrementPanic() {
	mc.panicsTotal.Inc()
}

// 自定义指标方法

// RegisterCustomMetric 注册自定义指标
func (mc *MetricsCollector) RegisterCustomMetric(name string, metric prometheus.Collector) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if _, exists := mc.customMetrics[name]; exists {
		return fmt.Errorf("metric %s already exists", name)
	}

	if err := prometheus.Register(metric); err != nil {
		return err
	}

	mc.customMetrics[name] = metric
	return nil
}

// GetCustomMetric 获取自定义指标
func (mc *MetricsCollector) GetCustomMetric(name string) (prometheus.Collector, bool) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metric, exists := mc.customMetrics[name]
	return metric, exists
}

// MetricsServer 指标服务器
type MetricsServer struct {
	server *http.Server
	port   string
}

// NewMetricsServer 创建指标服务器
func NewMetricsServer(port string) *MetricsServer {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return &MetricsServer{
		server: &http.Server{
			Addr:    ":" + port,
			Handler: mux,
		},
		port: port,
	}
}

// Start 启动指标服务器
func (ms *MetricsServer) Start() error {
	fmt.Printf("Starting metrics server on port %s\n", ms.port)
	return ms.server.ListenAndServe()
}

// Stop 停止指标服务器
func (ms *MetricsServer) Stop(ctx context.Context) error {
	return ms.server.Shutdown(ctx)
}

// HealthChecker 健康检查器
type HealthChecker struct {
	checks map[string]HealthCheck
	mu     sync.RWMutex
}

// HealthCheck 健康检查函数类型
type HealthCheck func() error

// HealthStatus 健康状态
type HealthStatus struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		checks: make(map[string]HealthCheck),
	}
}

// RegisterCheck 注册健康检查
func (hc *HealthChecker) RegisterCheck(name string, check HealthCheck) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.checks[name] = check
}

// CheckHealth 执行健康检查
func (hc *HealthChecker) CheckHealth() *HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	status := &HealthStatus{
		Status: "healthy",
		Checks: make(map[string]string),
	}

	for name, check := range hc.checks {
		if err := check(); err != nil {
			status.Checks[name] = fmt.Sprintf("unhealthy: %v", err)
			status.Status = "unhealthy"
		} else {
			status.Checks[name] = "healthy"
		}
	}

	return status
}

// HealthCheckMiddleware 健康检查中间件
func (hc *HealthChecker) HealthCheckMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			status := hc.CheckHealth()
			if status.Status == "healthy" {
				c.JSON(http.StatusOK, status)
			} else {
				c.JSON(http.StatusServiceUnavailable, status)
			}
			c.Abort()
			return
		}
		c.Next()
	}
}

// SystemMonitor 系统监控器
type SystemMonitor struct {
	metrics       *MetricsCollector
	healthChecker *HealthChecker
	logger        Logger
	stopChan      chan struct{}
	interval      time.Duration
}

// NewSystemMonitor 创建系统监控器
func NewSystemMonitor(metrics *MetricsCollector, healthChecker *HealthChecker, logger Logger) *SystemMonitor {
	return &SystemMonitor{
		metrics:       metrics,
		healthChecker: healthChecker,
		logger:        logger,
		stopChan:      make(chan struct{}),
		interval:      30 * time.Second, // 默认30秒更新一次
	}
}

// Start 启动系统监控
func (sm *SystemMonitor) Start() {
	ticker := time.NewTicker(sm.interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				sm.collectSystemMetrics()
			case <-sm.stopChan:
				ticker.Stop()
				return
			}
		}
	}()

	sm.logger.Info("System monitor started")
}

// Stop 停止系统监控
func (sm *SystemMonitor) Stop() {
	close(sm.stopChan)
	sm.logger.Info("System monitor stopped")
}

// collectSystemMetrics 收集系统指标
func (sm *SystemMonitor) collectSystemMetrics() {
	// 更新系统指标
	sm.metrics.UpdateSystemMetrics()

	// 执行健康检查
	health := sm.healthChecker.CheckHealth()
	if health.Status != "healthy" {
		sm.logger.WithField("health_status", health).Warn("System health check failed")
	}

	// 记录系统状态
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	sm.logger.WithFields(map[string]interface{}{
		"goroutines":    runtime.NumGoroutine(),
		"memory_alloc":  m.Alloc,
		"memory_sys":    m.Sys,
		"gc_cycles":     m.NumGC,
		"health_status": health.Status,
	}).Debug("System metrics collected")
}