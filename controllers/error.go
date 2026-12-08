package controllers

import (
	"log"
	"runtime/debug"

	"gomall/errx"

	"github.com/gin-gonic/gin"
)

func reportError(ctx *gin.Context, appErr *errx.AppError, cause error, message ...string) {
	messageText := appErr.Message
	if len(message) > 0 && message[0] != "" {
		messageText = message[0]
	}

	if cause == nil {
		cause = appErr.Err
	}

	reported := &errx.AppError{
		Code:    appErr.Code,
		Message: messageText,
		Status:  appErr.Status,
		Err:     cause,
	}
	_ = ctx.Error(reported)
	log.Printf("app error: %s: %v\n%s", reported.Message, cause, debug.Stack())
	ctx.Abort()
}
