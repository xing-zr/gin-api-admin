package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CodeOK    = 0
	CodeError = 1
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func JSON(c *gin.Context, httpStatus int, code int, message string, data interface{}) {
	c.JSON(httpStatus, Body{Code: code, Message: message, Data: data})
}

func OK(c *gin.Context, data interface{}) {
	JSON(c, http.StatusOK, CodeOK, "ok", data)
}

func Fail(c *gin.Context, httpStatus int, message string) {
	JSON(c, httpStatus, CodeError, message, nil)
}

func FailBadRequest(c *gin.Context, message string) {
	Fail(c, http.StatusBadRequest, message)
}

func FailUnauthorized(c *gin.Context, message string) {
	Fail(c, http.StatusUnauthorized, message)
}

func FailForbidden(c *gin.Context, message string) {
	Fail(c, http.StatusForbidden, message)
}

func FailServer(c *gin.Context, message string) {
	Fail(c, http.StatusInternalServerError, message)
}
