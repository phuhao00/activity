// Package monitoring - 日志系统
// Author: Activity Node Team
// Created: 2024

package monitoring

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Logger 日志器接口
type Logger interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
}

// logrusLogger logrus日志器实现
type logrusLogger struct {
	logger *logrus.Logger
	entry  *logrus.Entry
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `json:"level" yaml:"level"`           // 日志级别
	Format     string `json:"format" yaml:"format"`         // 日志格式 (json/text)
	Output     string `json:"output" yaml:"output"`         // 输出方式 (stdout/file/both)
	FilePath   string `json:"file_path" yaml:"file_path"`   // 日志文件路径
	MaxSize    int    `json:"max_size" yaml:"max_size"`     // 最大文件大小(MB)
	MaxBackups int    `json:"max_backups" yaml:"max_backups"` // 最大备份数
	MaxAge     int    `json:"max_age" yaml:"max_age"`       // 最大保存天数
	Compress   bool   `json:"compress" yaml:"compress"`     // 是否压缩
}

// DefaultLogConfig 默认日志配置
func DefaultLogConfig() *LogConfig {
	return &LogConfig{
		Level:      "info",
		Format:     "json",
		Output:     "both",
		FilePath:   "logs/activity-node.log",
		MaxSize:    100,
		MaxBackups: 10,
		MaxAge:     30,
		Compress:   true,
	}
}

// NewLogger 创建新的日志器
func NewLogger(config *LogConfig) (Logger, error) {
	logger := logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}
	logger.SetLevel(level)

	// 设置日志格式
	switch config.Format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	default:
		return nil, fmt.Errorf("unsupported log format: %s", config.Format)
	}

	// 设置输出
	if err := setupLogOutput(logger, config); err != nil {
		return nil, err
	}

	return &logrusLogger{
		logger: logger,
		entry:  logrus.NewEntry(logger),
	}, nil
}

// setupLogOutput 设置日志输出
func setupLogOutput(logger *logrus.Logger, config *LogConfig) error {
	var writers []io.Writer

	// 添加标准输出
	if config.Output == "stdout" || config.Output == "both" {
		writers = append(writers, os.Stdout)
	}

	// 添加文件输出
	if config.Output == "file" || config.Output == "both" {
		// 确保日志目录存在
		logDir := filepath.Dir(config.FilePath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}

		// 打开日志文件
		file, err := os.OpenFile(config.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		writers = append(writers, file)
	}

	if len(writers) == 0 {
		return fmt.Errorf("no log output configured")
	}

	// 设置多重输出
	if len(writers) == 1 {
		logger.SetOutput(writers[0])
	} else {
		logger.SetOutput(io.MultiWriter(writers...))
	}

	return nil
}

// 实现Logger接口

func (l *logrusLogger) Debug(args ...interface{}) {
	l.entry.Debug(args...)
}

func (l *logrusLogger) Info(args ...interface{}) {
	l.entry.Info(args...)
}

func (l *logrusLogger) Warn(args ...interface{}) {
	l.entry.Warn(args...)
}

func (l *logrusLogger) Error(args ...interface{}) {
	l.entry.Error(args...)
}

func (l *logrusLogger) Fatal(args ...interface{}) {
	l.entry.Fatal(args...)
}

func (l *logrusLogger) Debugf(format string, args ...interface{}) {
	l.entry.Debugf(format, args...)
}

func (l *logrusLogger) Infof(format string, args ...interface{}) {
	l.entry.Infof(format, args...)
}

func (l *logrusLogger) Warnf(format string, args ...interface{}) {
	l.entry.Warnf(format, args...)
}

func (l *logrusLogger) Errorf(format string, args ...interface{}) {
	l.entry.Errorf(format, args...)
}

func (l *logrusLogger) Fatalf(format string, args ...interface{}) {
	l.entry.Fatalf(format, args...)
}

func (l *logrusLogger) WithField(key string, value interface{}) Logger {
	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithField(key, value),
	}
}

func (l *logrusLogger) WithFields(fields map[string]interface{}) Logger {
	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithFields(fields),
	}
}

// GinLogger Gin框架日志中间件
func GinLogger(logger Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录日志
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()
		userAgent := c.Request.UserAgent()

		if raw != "" {
			path = path + "?" + raw
		}

		logFields := map[string]interface{}{
			"status_code": statusCode,
			"latency":     latency,
			"client_ip":   clientIP,
			"method":      method,
			"path":        path,
			"body_size":   bodySize,
			"user_agent":  userAgent,
		}

		// 根据状态码选择日志级别
		if statusCode >= 500 {
			logger.WithFields(logFields).Error("Server error")
		} else if statusCode >= 400 {
			logger.WithFields(logFields).Warn("Client error")
		} else {
			logger.WithFields(logFields).Info("Request processed")
		}
	}
}

// RequestLogger 请求日志记录器
type RequestLogger struct {
	logger Logger
}

// NewRequestLogger 创建请求日志记录器
func NewRequestLogger(logger Logger) *RequestLogger {
	return &RequestLogger{
		logger: logger,
	}
}

// LogRequest 记录请求日志
func (rl *RequestLogger) LogRequest(c *gin.Context, duration time.Duration) {
	fields := map[string]interface{}{
		"method":      c.Request.Method,
		"path":        c.Request.URL.Path,
		"status_code": c.Writer.Status(),
		"duration":    duration,
		"client_ip":   c.ClientIP(),
		"user_agent":  c.Request.UserAgent(),
	}

	if userID := c.GetString("user_id"); userID != "" {
		fields["user_id"] = userID
	}

	if requestID := c.GetString("request_id"); requestID != "" {
		fields["request_id"] = requestID
	}

	rl.logger.WithFields(fields).Info("HTTP Request")
}

// LogError 记录错误日志
func (rl *RequestLogger) LogError(c *gin.Context, err error) {
	fields := map[string]interface{}{
		"method":    c.Request.Method,
		"path":      c.Request.URL.Path,
		"client_ip": c.ClientIP(),
		"error":     err.Error(),
	}

	if userID := c.GetString("user_id"); userID != "" {
		fields["user_id"] = userID
	}

	if requestID := c.GetString("request_id"); requestID != "" {
		fields["request_id"] = requestID
	}

	rl.logger.WithFields(fields).Error("Request Error")
}

// BusinessLogger 业务日志记录器
type BusinessLogger struct {
	logger Logger
}

// NewBusinessLogger 创建业务日志记录器
func NewBusinessLogger(logger Logger) *BusinessLogger {
	return &BusinessLogger{
		logger: logger,
	}
}

// LogUserAction 记录用户行为日志
func (bl *BusinessLogger) LogUserAction(userID, action string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"user_id": userID,
		"action":  action,
		"type":    "user_action",
	}

	for k, v := range details {
		fields[k] = v
	}

	bl.logger.WithFields(fields).Info("User Action")
}

// LogActivityEvent 记录活动事件日志
func (bl *BusinessLogger) LogActivityEvent(activityID, event string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"activity_id": activityID,
		"event":       event,
		"type":        "activity_event",
	}

	for k, v := range details {
		fields[k] = v
	}

	bl.logger.WithFields(fields).Info("Activity Event")
}

// LogSystemEvent 记录系统事件日志
func (bl *BusinessLogger) LogSystemEvent(event string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"event": event,
		"type":  "system_event",
	}

	for k, v := range details {
		fields[k] = v
	}

	bl.logger.WithFields(fields).Info("System Event")
}

// LogSecurityEvent 记录安全事件日志
func (bl *BusinessLogger) LogSecurityEvent(event string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"event": event,
		"type":  "security_event",
	}

	for k, v := range details {
		fields[k] = v
	}

	bl.logger.WithFields(fields).Warn("Security Event")
}