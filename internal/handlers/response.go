package handlers

import (
	"github.com/gin-gonic/gin"
)

type APIError struct {
	Code           int    `json:"code"`
	DisplayMessage string `json:"displayMessage"`
	ErrorMessage   string `json:"errorMessage"`
}

type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

func OK(c *gin.Context, message string, data any) {
	c.JSON(200, Envelope{Success: true, Message: message, Data: data})
}

func Fail(c *gin.Context, code int, display, detail string) {
	c.AbortWithStatusJSON(code, Envelope{
		Success: false,
		Message: display,
		Error:   &APIError{Code: code, DisplayMessage: display, ErrorMessage: detail},
	})
}
