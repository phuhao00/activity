// Package models - 通用响应模型
// Author: Activity Node Team
// Created: 2024

package models

import (
	"net/http"
	"time"
)

// Response 通用API响应结构
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// PageResponse 分页响应结构
type PageResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Pagination Pagination `json:"pagination"`
	Timestamp int64       `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Code      int                    `json:"code"`
	Message   string                 `json:"message"`
	Error     string                 `json:"error,omitempty"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp int64                  `json:"timestamp"`
	RequestID string                 `json:"request_id,omitempty"`
}

// 预定义的响应码
const (
	// 成功响应码
	CodeSuccess = 200
	CodeCreated = 201

	// 客户端错误响应码
	CodeBadRequest          = 400
	CodeUnauthorized        = 401
	CodeForbidden           = 403
	CodeNotFound            = 404
	CodeMethodNotAllowed    = 405
	CodeConflict            = 409
	CodeValidationFailed    = 422
	CodeTooManyRequests     = 429

	// 服务器错误响应码
	CodeInternalServerError = 500
	CodeBadGateway          = 502
	CodeServiceUnavailable  = 503
	CodeGatewayTimeout      = 504

	// 业务错误响应码
	CodeActivityNotFound     = 1001
	CodeActivityExpired      = 1002
	CodeActivityFull         = 1003
	CodeAlreadyParticipated  = 1004
	CodeInsufficientLevel    = 1005
	CodeRewardNotAvailable   = 1006
	CodeRewardAlreadyClaimed = 1007
	CodeUserNotFound         = 2001
	CodeUserInactive         = 2002
	CodeInvalidCredentials   = 2003
	CodeTokenExpired         = 2004
	CodePermissionDenied     = 2005
)

// 预定义的响应消息
var ResponseMessages = map[int]string{
	CodeSuccess:              "Success",
	CodeCreated:              "Created",
	CodeBadRequest:           "Bad Request",
	CodeUnauthorized:         "Unauthorized",
	CodeForbidden:            "Forbidden",
	CodeNotFound:             "Not Found",
	CodeMethodNotAllowed:     "Method Not Allowed",
	CodeConflict:             "Conflict",
	CodeValidationFailed:     "Validation Failed",
	CodeTooManyRequests:      "Too Many Requests",
	CodeInternalServerError:  "Internal Server Error",
	CodeBadGateway:           "Bad Gateway",
	CodeServiceUnavailable:   "Service Unavailable",
	CodeGatewayTimeout:       "Gateway Timeout",
	CodeActivityNotFound:     "Activity not found",
	CodeActivityExpired:      "Activity has expired",
	CodeActivityFull:         "Activity is full",
	CodeAlreadyParticipated:  "Already participated in this activity",
	CodeInsufficientLevel:    "Insufficient user level",
	CodeRewardNotAvailable:   "Reward not available",
	CodeRewardAlreadyClaimed: "Reward already claimed",
	CodeUserNotFound:         "User not found",
	CodeUserInactive:         "User is inactive",
	CodeInvalidCredentials:   "Invalid credentials",
	CodeTokenExpired:         "Token has expired",
	CodePermissionDenied:     "Permission denied",
}

// NewResponse 创建成功响应
func NewResponse(code int, data interface{}) *Response {
	message, exists := ResponseMessages[code]
	if !exists {
		message = "Unknown"
	}

	return &Response{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) *Response {
	return NewResponse(CodeSuccess, data)
}

// NewCreatedResponse 创建创建成功响应
func NewCreatedResponse(data interface{}) *Response {
	return NewResponse(CodeCreated, data)
}

// NewPageResponse 创建分页响应
func NewPageResponse(data interface{}, page, pageSize int, total int64) *PageResponse {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &PageResponse{
		Code:    CodeSuccess,
		Message: ResponseMessages[CodeSuccess],
		Data:    data,
		Pagination: Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
		Timestamp: time.Now().Unix(),
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code int, err error) *ErrorResponse {
	message, exists := ResponseMessages[code]
	if !exists {
		message = "Unknown Error"
	}

	errorResp := &ErrorResponse{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	}

	if err != nil {
		errorResp.Error = err.Error()
	}

	return errorResp
}

// NewValidationErrorResponse 创建验证错误响应
func NewValidationErrorResponse(details map[string]interface{}) *ErrorResponse {
	return &ErrorResponse{
		Code:      CodeValidationFailed,
		Message:   ResponseMessages[CodeValidationFailed],
		Details:   details,
		Timestamp: time.Now().Unix(),
	}
}

// SetRequestID 设置请求ID
func (r *Response) SetRequestID(requestID string) *Response {
	r.RequestID = requestID
	return r
}

// SetRequestID 设置请求ID
func (r *PageResponse) SetRequestID(requestID string) *PageResponse {
	r.RequestID = requestID
	return r
}

// SetRequestID 设置请求ID
func (r *ErrorResponse) SetRequestID(requestID string) *ErrorResponse {
	r.RequestID = requestID
	return r
}

// GetHTTPStatus 获取HTTP状态码
func GetHTTPStatus(code int) int {
	switch {
	case code >= 200 && code < 300:
		return code
	case code >= 400 && code < 500:
		return code
	case code >= 500 && code < 600:
		return code
	case code >= 1000 && code < 2000: // 活动相关错误
		return http.StatusBadRequest
	case code >= 2000 && code < 3000: // 用户相关错误
		if code == CodeUnauthorized || code == CodeTokenExpired {
			return http.StatusUnauthorized
		}
		if code == CodePermissionDenied {
			return http.StatusForbidden
		}
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}