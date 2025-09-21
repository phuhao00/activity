// Package handler - 活动HTTP处理器
// Author: Activity Node Team
// Created: 2024

package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"activity-node/internal/middleware"
	"activity-node/internal/models"
	"activity-node/internal/repository"
	"activity-node/internal/service"
)

// ActivityHandler 活动处理器
type ActivityHandler struct {
	activityService service.ActivityService
	validator       *validator.Validate
}

// NewActivityHandler 创建活动处理器
func NewActivityHandler(activityService service.ActivityService) *ActivityHandler {
	return &ActivityHandler{
		activityService: activityService,
		validator:       validator.New(),
	}
}

// CreateActivity 创建活动
// @Summary 创建活动
// @Description 创建新的活动
// @Tags activities
// @Accept json
// @Produce json
// @Param activity body service.CreateActivityRequest true "活动信息"
// @Success 201 {object} models.Response{data=models.Activity}
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities [post]
func (h *ActivityHandler) CreateActivity(c *gin.Context) {
	var req service.CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	// 验证请求参数
	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewValidationErrorResponse(
			map[string]interface{}{"validation_errors": err.Error()},
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	activity, err := h.activityService.CreateActivity(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeInternalServerError,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusCreated, models.NewCreatedResponse(activity).SetRequestID(middleware.GetRequestID(c)))
}

// GetActivity 获取活动详情
// @Summary 获取活动详情
// @Description 根据ID获取活动详情
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response{data=models.Activity}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities/{id} [get]
func (h *ActivityHandler) GetActivity(c *gin.Context) {
	id := c.Param("id")
	activity, err := h.activityService.GetActivity(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			models.CodeActivityNotFound,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(activity).SetRequestID(middleware.GetRequestID(c)))
}

// UpdateActivity 更新活动
// @Summary 更新活动
// @Description 更新活动信息
// @Tags activities
// @Accept json
// @Produce json
// @Param id path string true "活动ID"
// @Param activity body service.UpdateActivityRequest true "更新信息"
// @Success 200 {object} models.Response{data=models.Activity}
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id} [put]
func (h *ActivityHandler) UpdateActivity(c *gin.Context) {
	id := c.Param("id")
	var req service.UpdateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			models.CodeBadRequest,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	activity, err := h.activityService.UpdateActivity(c.Request.Context(), id, &req)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(activity).SetRequestID(middleware.GetRequestID(c)))
}

// DeleteActivity 删除活动
// @Summary 删除活动
// @Description 删除活动
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id} [delete]
func (h *ActivityHandler) DeleteActivity(c *gin.Context) {
	id := c.Param("id")
	err := h.activityService.DeleteActivity(c.Request.Context(), id)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Activity deleted successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// ListActivities 获取活动列表
// @Summary 获取活动列表
// @Description 分页获取活动列表
// @Tags activities
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param type query string false "活动类型"
// @Param status query string false "活动状态"
// @Param keyword query string false "搜索关键词"
// @Success 200 {object} models.PageResponse{data=[]models.Activity}
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities [get]
func (h *ActivityHandler) ListActivities(c *gin.Context) {
	page, _ := c.Get("page")
	pageSize, _ := c.Get("page_size")

	filter := repository.ActivityFilter{
		Type:    models.ActivityType(c.Query("type")),
		Status:  models.ActivityStatus(c.Query("status")),
		Keyword: c.Query("keyword"),
	}

	// 解析时间参数
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := strconv.ParseInt(startTimeStr, 10, 64); err == nil {
			filter.StartTime = startTime
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := strconv.ParseInt(endTimeStr, 10, 64); err == nil {
			filter.EndTime = endTime
		}
	}

	activities, total, err := h.activityService.ListActivities(
		c.Request.Context(),
		filter,
		page.(int),
		pageSize.(int),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeInternalServerError,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	response := models.NewPageResponse(activities, page.(int), pageSize.(int), total)
	c.JSON(http.StatusOK, response.SetRequestID(middleware.GetRequestID(c)))
}

// GetActiveActivities 获取活跃活动
// @Summary 获取活跃活动
// @Description 获取当前活跃的活动列表
// @Tags activities
// @Produce json
// @Success 200 {object} models.Response{data=[]models.Activity}
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities/active [get]
func (h *ActivityHandler) GetActiveActivities(c *gin.Context) {
	activities, err := h.activityService.GetActiveActivities(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			models.CodeInternalServerError,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(activities).SetRequestID(middleware.GetRequestID(c)))
}

// JoinActivity 参与活动
// @Summary 参与活动
// @Description 用户参与指定活动
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response{data=models.ActivityParticipant}
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities/{id}/join [post]
func (h *ActivityHandler) JoinActivity(c *gin.Context) {
	activityID := c.Param("id")
	userID := middleware.GetUserID(c)

	if userID == "" {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeUnauthorized,
			nil,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	participant, err := h.activityService.JoinActivity(c.Request.Context(), activityID, userID)
	if err != nil {
		code := models.CodeInternalServerError
		switch err.Error() {
		case "activity not found":
			code = models.CodeActivityNotFound
		case "already participated in this activity":
			code = models.CodeAlreadyParticipated
		case "cannot participate in this activity":
			code = models.CodeActivityFull
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(participant).SetRequestID(middleware.GetRequestID(c)))
}

// GetActivityProgress 获取活动进度
// @Summary 获取活动进度
// @Description 获取用户在指定活动中的进度
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response{data=models.ActivityParticipant}
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities/{id}/progress [get]
func (h *ActivityHandler) GetActivityProgress(c *gin.Context) {
	activityID := c.Param("id")
	userID := middleware.GetUserID(c)

	if userID == "" {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeUnauthorized,
			nil,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	participant, err := h.activityService.GetActivityProgress(c.Request.Context(), activityID, userID)
	if err != nil || participant == nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			models.CodeNotFound,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(participant).SetRequestID(middleware.GetRequestID(c)))
}

// UpdateActivityProgress 更新活动进度
// @Summary 更新活动进度
// @Description 更新用户在指定活动中的进度
// @Tags activities
// @Accept json
// @Produce json
// @Param id path string true "活动ID"
// @Param progress body object{progress=int} true "进度信息"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/activities/{id}/progress [put]
func (h *ActivityHandler) UpdateActivityProgress(c *gin.Context) {
	activityID := c.Param("id")
	userID := middleware.GetUserID(c)

	if userID == "" {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			models.CodeUnauthorized,
			nil,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	var req struct {
		Progress int `json:"progress" validate:"min=0,max=100"`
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

	err := h.activityService.UpdateActivityProgress(c.Request.Context(), activityID, userID, req.Progress)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "participant not found" {
			code = models.CodeNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Progress updated successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// PublishActivity 发布活动
// @Summary 发布活动
// @Description 将草稿状态的活动发布为活跃状态
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id}/publish [post]
func (h *ActivityHandler) PublishActivity(c *gin.Context) {
	id := c.Param("id")
	err := h.activityService.PublishActivity(c.Request.Context(), id)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Activity published successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// PauseActivity 暂停活动
// @Summary 暂停活动
// @Description 暂停活跃状态的活动
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id}/pause [post]
func (h *ActivityHandler) PauseActivity(c *gin.Context) {
	id := c.Param("id")
	err := h.activityService.PauseActivity(c.Request.Context(), id)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Activity paused successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// EndActivity 结束活动
// @Summary 结束活动
// @Description 结束活动
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id}/end [post]
func (h *ActivityHandler) EndActivity(c *gin.Context) {
	id := c.Param("id")
	err := h.activityService.EndActivity(c.Request.Context(), id)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{"message": "Activity ended successfully"}).SetRequestID(middleware.GetRequestID(c)))
}

// GetActivityStats 获取活动统计
// @Summary 获取活动统计
// @Description 获取活动的统计信息
// @Tags activities
// @Produce json
// @Param id path string true "活动ID"
// @Success 200 {object} models.Response{data=service.ActivityStats}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/admin/activities/{id}/stats [get]
func (h *ActivityHandler) GetActivityStats(c *gin.Context) {
	id := c.Param("id")
	stats, err := h.activityService.GetActivityStats(c.Request.Context(), id)
	if err != nil {
		code := models.CodeInternalServerError
		if err.Error() == "activity not found" {
			code = models.CodeActivityNotFound
		}
		c.JSON(models.GetHTTPStatus(code), models.NewErrorResponse(
			code,
			err,
		).SetRequestID(middleware.GetRequestID(c)))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(stats).SetRequestID(middleware.GetRequestID(c)))
}