package utils

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// Response 统一响应结构体
type Response struct {
	Code    int         `json:"code"`    // 状态码
	Message string      `json:"message"` // 消息
	Data    interface{} `json:"data"`    // 数据
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, message string, data interface{}) {
	response := Response{
		Code:    200,
		Message: message,
		Data:    data,
	}
	c.JSON(http.StatusOK, response)
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, httpCode int, message string, details string) {
	response := Response{
		Code:    httpCode,
		Message: message,
		Data:    details,
	}
	c.JSON(httpCode, response)
}

// CreatedResponse 创建成功响应
func CreatedResponse(c *gin.Context, message string, data interface{}) {
	response := Response{
		Code:    201,
		Message: message,
		Data:    data,
	}
	c.JSON(http.StatusCreated, response)
}

// NoContentResponse 无内容响应
func NoContentResponse(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// BadRequestResponse 400错误响应
func BadRequestResponse(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusBadRequest, message, "")
}

// UnauthorizedResponse 401错误响应
func UnauthorizedResponse(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusUnauthorized, message, "")
}

// ForbiddenResponse 403错误响应
func ForbiddenResponse(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusForbidden, message, "")
}

// NotFoundResponse 404错误响应
func NotFoundResponse(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusNotFound, message, "")
}

// InternalServerErrorResponse 500错误响应
func InternalServerErrorResponse(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusInternalServerError, message, "")
}

// PaginationResponse 分页响应结构体
type PaginationResponse struct {
	Page     int         `json:"page"`      // 当前页码
	Size     int         `json:"size"`      // 每页数量
	Total    int64       `json:"total"`     // 总记录数
	TotalPages int        `json:"total_pages"` // 总页数
	Data     interface{} `json:"data"`      // 数据列表
}

// Pagination 分页响应
func Pagination(c *gin.Context, page, size int, total int64, data interface{}) {
	totalPages := int((total + int64(size) - 1) / int64(size))
	
	response := PaginationResponse{
		Page:       page,
		Size:       size,
		Total:      total,
		TotalPages: totalPages,
		Data:       data,
	}
	
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "获取成功",
		Data:    response,
	})
}