package response

import "github.com/gin-gonic/gin"

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func OK(c *gin.Context, data interface{}, message string) {
	c.JSON(200, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(c *gin.Context, data interface{}, message string) {
	c.JSON(201, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func BadRequest(c *gin.Context, err string) {
	c.JSON(400, APIResponse{Success: false, Error: err})
}

func Unauthorized(c *gin.Context, err string) {
	c.JSON(401, APIResponse{Success: false, Error: err})
}

func Forbidden(c *gin.Context, err string) {
	c.JSON(403, APIResponse{Success: false, Error: err})
}

func NotFound(c *gin.Context, err string) {
	c.JSON(404, APIResponse{Success: false, Error: err})
}

func InternalError(c *gin.Context, err string) {
	c.JSON(500, APIResponse{Success: false, Error: err})
}
