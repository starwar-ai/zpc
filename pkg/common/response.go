package common

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// Response 统一响应结构
type Response struct {
	State   string      `json:"state"`   // success, failed
	Data    interface{} `json:"data"`    // 响应数据
	Message string      `json:"message"` // 消息描述
}

// Success 成功响应
func Success(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, Response{
		State:   "success",
		Data:    data,
		Message: message,
	})
}

// Failed 失败响应
func Failed(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		State:   "failed",
		Data:    data,
		Message: message,
	})
}

// FailedWithStatus 失败响应(自定义HTTP状态码)
func FailedWithStatus(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, Response{
		State:   "failed",
		Data:    data,
		Message: message,
	})
}

// InternalError 内部错误响应
func InternalError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, Response{
		State:   "failed",
		Data:    err.Error(),
		Message: "服务器内部错误",
	})
}

// BadRequest 参数错误响应
func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		State:   "failed",
		Data:    message,
		Message: "参数错误",
	})
}

// Unauthorized 未授权响应
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		State:   "failed",
		Data:    message,
		Message: "权限不足",
	})
}
