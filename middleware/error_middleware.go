package middleware

import (
	"errors"
	"net/http"

	"gomall/errx"
	"gomall/response"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		if appErr, ok := errors.AsType[*errx.AppError](err); ok {
			c.AbortWithStatusJSON(appErr.Status, response.Response[any]{
				Code:    appErr.Code,
				Data:    nil,
				Message: appErr.Message,
			})
			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response[any]{
			Code:    http.StatusInternalServerError,
			Data:    nil,
			Message: "Internal server error",
		})
	}
}
