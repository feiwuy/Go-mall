// Package middleware 存储中间件
package middleware

import (
	"log"

	"gomall/errx"
	"gomall/global"
	"gomall/models"
	"gomall/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 是一个鉴权中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 从请求中获取Authorization
		token := ctx.GetHeader("Authorization")
		if token == "" {
			log.Print("failed to authorization, error = Missing Authorization Header")
			ctx.Error(errx.WithMessage(errx.ErrUnauthorized, "Missing Authorization Header"))
			ctx.Abort()
			return
		}

		// 解析token获取username
		username, userID, ver, err := utils.ParseJWT(token)
		if err != nil {
			log.Printf("failed to prase token, error = %v", err)
			ctx.Error(errx.WithMessage(errx.ErrUnauthorized, "invalid token"))
			ctx.Abort()
			return
		}

		// 设置上下文的username
		ctx.Set("username", username)

		// 判断用户是否被删除并获取id和ver
		var user models.User
		if err := global.DB.First(&user, userID).Error; err != nil {
			log.Printf("failed to login, error = %v", err)
			ctx.Error(errx.WithMessage(errx.ErrUnauthorized, "invalid token"))
			ctx.Abort()
			return
		}

		if ver != user.TokenVersion {
			ctx.Error(errx.WithMessage(errx.ErrUnauthorized, "invalid token"))
			ctx.Abort()
			return
		}

		// 将用户信息传入上下文
		ctx.Set("user_id", userID)
		ctx.Set("user", user)

		// 调用下一个处理函数
		ctx.Next()
	}
}
