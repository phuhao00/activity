// Package handler - 用户HTTP处理器
// Author: Activity Node Team
// Created: 2024

package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"

	"activity-node/internal/middleware"
	"activity-node/internal/models"
	"activity-node/internal/service"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService service.UserService
	validator   *validator.Validate
	jwtSecret   string
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.New(),
		jwtSecret:   jwtSecret,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User         *models.User `json:"user"`
	Token        string       `json:"token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    int64        `json:"expires_at"`
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取访问令牌
// @Tags auth
// @Accept json
// @Produce json
// @Param login body LoginRequest true "登录信息"
// @Success 200 {object} models.Response{data=LoginResponse}
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewValidationErrorResponse(
			map[string]interface{}{"validation_errors": err.Error()},
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 认证用户
	user, err := h.userService.AuthenticateUser(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeInvalidCredentials,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 生成JWT token
	token, refreshToken, expiresAt, err := h.generateTokens(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeInternalServerError,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	response := LoginResponse{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response).SetRequestID(middleware.GetRequestID(c)))
}

// Register 用户注册
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags auth
// @Accept json
// @Produce json
// @Param register body service.CreateUserRequest true "注册信息"
// @Success 201 {object} models.Response{data=models.User}
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req service.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewValidationErrorResponse(
			map[string]interface{}{"validation_errors": err.Error()},
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 设置默认角色为玩家
	if req.Role == "" {
		req.Role = models.UserRolePlayer
	}

	user, err := h.userService.CreateUser(c.Request.Context(), &req)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "username already exists" || err.Error() == "email already exists" {
			code = models.CodeConflict
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusCreated, models.NewCreatedResponse(user).SetRequestID(middleware.GetRequestID(c)))
}

// RefreshToken 刷新令牌
// @Summary 刷新访问令牌
// @Description 使用刷新令牌获取新的访问令牌
// @Tags auth
// @Accept json
// @Produce json
// @Param refresh body object{refresh_token=string} true "刷新令牌"
// @Success 200 {object} models.Response{data=LoginResponse}
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 验证刷新令牌
	claims, err := h.validateRefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeTokenExpired,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 获取用户信息
	user, err := h.userService.GetUser(c.Request.Context(), claims.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeUserNotFound,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 生成新的令牌
	token, refreshToken, expiresAt, err := h.generateTokens(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeInternalServerError,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	response := LoginResponse{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response).SetRequestID(middleware.GetRequestID(c)))
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出，使令牌失效
// @Tags auth
// @Produce json
// @Success 200 {object} models.Response
// @Router /api/v1/auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	// 这里可以实现令牌黑名单机制
	// 目前只是简单返回成功
	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Logged out successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// GetProfile 获取用户资料
// @Summary 获取用户资料
// @Description 获取当前用户的资料信息
// @Tags users
// @Produce json
// @Success 200 {object} models.Response{data=models.User}
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeUserNotFound,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(user).SetRequestID(middleware.GetRequestID(c)))
}

// UpdateProfile 更新用户资料
// @Summary 更新用户资料
// @Description 更新当前用户的资料信息
// @Tags users
// @Accept json
// @Produce json
// @Param profile body service.UpdateUserRequest true "更新信息"
// @Success 200 {object} models.Response{data=models.User}
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/user/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 普通用户不能修改角色和状态
	req.Role = nil
	req.Status = nil

	user, err := h.userService.UpdateUser(c.Request.Context(), userID, &req)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "username already exists" || err.Error() == "email already exists" {
			code = models.CodeConflict
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(user).SetRequestID(middleware.GetRequestID(c)))
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 修改当前用户的密码
// @Tags users
// @Accept json
// @Produce json
// @Param password body object{old_password=string,new_password=string} true "密码信息"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/user/change-password [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		OldPassword string `json:"old_password" validate:"required"`
		NewPassword string `json:"new_password" validate:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewValidationErrorResponse(
			map[string]interface{}{"validation_errors": err.Error()},
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "invalid old password" {
			code = models.CodeInvalidCredentials
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Password changed successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// generateTokens 生成访问令牌和刷新令牌
func (h *UserHandler) generateTokens(user *models.User) (string, string, int64, error) {
	now := time.Now()
	expiresAt := now.Add(24 * time.Hour) // 24小时过期
	refreshExpiresAt := now.Add(7 * 24 * time.Hour) // 7天过期

	// 生成访问令牌
	claims := &middleware.JWTClaims{
		UserID:   user.ID.Hex(),
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "activity-node",
			Subject:   user.ID.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		return "", "", 0, err
	}

	// 生成刷新令牌
	refreshClaims := &middleware.JWTClaims{
		UserID:   user.ID.Hex(),
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExpiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "activity-node-refresh",
			Subject:   user.ID.Hex(),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(h.jwtSecret))
	if err != nil {
		return "", "", 0, err
	}

	return tokenString, refreshTokenString, expiresAt.Unix(), nil
}

// validateRefreshToken 验证刷新令牌
func (h *UserHandler) validateRefreshToken(tokenString string) (*middleware.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &middleware.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*middleware.JWTClaims); ok && token.Valid {
		// 检查是否是刷新令牌
		if claims.Issuer != "activity-node-refresh" {
			return nil, jwt.ErrInvalidKey
		}
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}

// 以下是占位符方法，需要根据实际需求实现

func (h *UserHandler) GetUser(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) BanUser(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) UnbanUser(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetUserActivities(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetUserRewards(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) ClaimReward(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetSystemConfig(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) UpdateSystemConfig(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetSystemStats(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetDashboard(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetActivityAnalytics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetUserAnalytics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetSystemHealth(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetSystemMetrics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetSystemAlerts(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) ResolveAlert(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetNodes(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetNode(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetNodeMetrics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) GetLogs(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *UserHandler) SearchLogs(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}

func (h *ActivityHandler) GetActivityParticipants(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Not implemented"})
}