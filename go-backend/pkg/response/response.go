package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 标准HTTP状态码常量
const (
	// 2xx - 成功
	StatusOK        = http.StatusOK        // 200 - 请求成功
	StatusCreated   = http.StatusCreated   // 201 - 资源创建成功
	StatusAccepted  = http.StatusAccepted  // 202 - 请求已接受，但处理尚未完成
	StatusNoContent = http.StatusNoContent // 204 - 请求成功，但没有返回内容

	// 4xx - 客户端错误
	StatusBadRequest          = http.StatusBadRequest          // 400 - 请求无效
	StatusUnauthorized        = http.StatusUnauthorized        // 401 - 未授权
	StatusForbidden           = http.StatusForbidden           // 403 - 禁止访问
	StatusNotFound            = http.StatusNotFound            // 404 - 资源不存在
	StatusMethodNotAllowed    = http.StatusMethodNotAllowed    // 405 - 方法不允许
	StatusConflict            = http.StatusConflict            // 409 - 请求冲突
	StatusUnprocessableEntity = http.StatusUnprocessableEntity // 422 - 请求格式正确但语义错误

	// 5xx - 服务器错误
	StatusInternalServerError = http.StatusInternalServerError // 500 - 服务器内部错误
	StatusServiceUnavailable  = http.StatusServiceUnavailable  // 503 - 服务不可用
)

// 自定义业务状态码
const (
	// 业务成功码
	CodeSuccess = 0 // 业务处理成功

	// 业务错误码 - 通用错误 (1000-1999)
	CodeInvalidParams = 1000 // 参数无效
	CodeUnauthorized  = 1001 // 未授权
	CodeForbidden     = 1002 // 禁止访问
	CodeNotFound      = 1003 // 资源不存在
	CodeInternalError = 1004 // 内部错误

	// 业务错误码 - 用户认证相关 (2000-2999)
	CodeInvalidCredentials = 2000 // 无效的凭证
	CodeTokenExpired       = 2001 // 令牌过期
	CodeInvalidToken       = 2002 // 无效的令牌
	CodeAccountLocked      = 2003 // 账户已锁定

	// 业务错误码 - 文章相关 (3000-3999)
	CodeArticleNotFound     = 3000 // 文章不存在
	CodeArticleCreateFailed = 3001 // 文章创建失败
	CodeArticleUpdateFailed = 3002 // 文章更新失败
	CodeArticleDeleteFailed = 3003 // 文章删除失败
)

// ======================================================
// Response 定义API响应的标准结构，使用泛型参数T表示数据类型
type Response[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// ======================================================

// Success 返回成功响应
func Success[T any](c *gin.Context, data T) {
	c.JSON(StatusOK, Response[T]{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// Created 返回资源创建成功响应
func Created[T any](c *gin.Context, data T) {
	c.JSON(StatusCreated, Response[T]{
		Code:    CodeSuccess,
		Message: "created",
		Data:    data,
	})
}

// NoContent 返回无内容成功响应
func NoContent(c *gin.Context) {
	c.Status(StatusNoContent)
}

// Error 返回错误响应
func Error(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Response[any]{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// ======================================================
// BadRequest 返回400错误响应
func BadRequest(c *gin.Context, message string) {
	Error(c, StatusBadRequest, CodeInvalidParams, message)
}

// Unauthorized 返回401错误响应
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "未授权访问"
	}
	Error(c, StatusUnauthorized, CodeUnauthorized, message)
}

// Forbidden 返回403错误响应
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "禁止访问"
	}
	Error(c, StatusForbidden, CodeForbidden, message)
}

// NotFound 返回404错误响应
func NotFound(c *gin.Context, message string) {
	if message == "" {
		message = "资源不存在"
	}
	Error(c, StatusNotFound, CodeNotFound, message)
}

// InternalError 返回500错误响应
func InternalError(c *gin.Context, message string) {
	if message == "" {
		message = "服务器内部错误"
	}
	Error(c, StatusInternalServerError, CodeInternalError, message)
}

// ValidationError 返回422验证错误响应
func ValidationError(c *gin.Context, message string) {
	Error(c, StatusUnprocessableEntity, CodeInvalidParams, message)
}

// ======================================================
