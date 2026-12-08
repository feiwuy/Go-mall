package middleware

import (
	"errors"
	"net/http"

	"gomall/errx"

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
			c.AbortWithStatusJSON(appErr.Status, gin.H{
				"code":    appErr.Code,
				"message": appErr.Message,
			})
			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "Internal server error",
		})
	}
}
