// Package response provide a unified response structure
package response

import "github.com/gin-gonic/gin"

type Response[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Message string `json:"message"`
}

func Success[T any](ctx *gin.Context, status int, message string, data T) {
	ctx.JSON(status, Response[T]{Code: status, Data: data, Message: message})
}

func Message(ctx *gin.Context, status int, message string) {
	Success[any](ctx, status, message, nil)
}
