package response

import "github.com/gin-gonic/gin"

// SuccessResponse 成功响应
type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, SuccessResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage 返回带自定义消息的成功响应
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(200, SuccessResponse{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

// Error 返回错误响应
func Error(c *gin.Context, code int, message string, err error) {
	response := ErrorResponse{
		Code:    code,
		Message: message,
	}
	if err != nil {
		response.Error = err.Error()
	}
	c.JSON(code, response)
}

// BadRequest 返回400错误
func BadRequest(c *gin.Context, message string, err error) {
	Error(c, 400, message, err)
}

// Unauthorized 返回401错误
func Unauthorized(c *gin.Context, message string) {
	Error(c, 401, message, nil)
}

// Forbidden 返回403错误
func Forbidden(c *gin.Context, message string) {
	Error(c, 403, message, nil)
}

// NotFound 返回404错误
func NotFound(c *gin.Context, message string) {
	Error(c, 404, message, nil)
}

// InternalServerError 返回500错误
func InternalServerError(c *gin.Context, message string, err error) {
	Error(c, 500, message, err)
}