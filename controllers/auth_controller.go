// Package controllers storages the program controller
package controllers

import (
	"errors"
	"log"
	"net/http"

	"gomall/global"
	"gomall/models"
	"gomall/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Register 存储注册逻辑
func Register(ctx *gin.Context) {
	type Input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var input Input

	// 绑定数据给User
	if err := ctx.ShouldBindJSON(&input); err != nil {
		log.Printf("failed to bind user, err = %v:", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	if input.Username == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能为空"})
		return
	}
	if len(input.Password) < 6 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码至少6位"})
		return
	}

	// 判断用户名是否被注册
	var Count int64
	if err := global.DB.Model(&models.User{}).Where("username = ?", input.Username).Count(&Count).Error; err != nil {
		log.Printf("failed to register, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}
	if Count > 0 {
		ctx.JSON(http.StatusConflict, gin.H{"error": "该用户名已被占用"})
		return
	}

	// 将密码加密
	hashedPwd, err := utils.HashPwd(input.Password)
	if err != nil {
		log.Printf("failed to hash pwd, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	// 修改密码为加密后的
	input.Password = hashedPwd

	// 插入数据
	if err := global.DB.Create(&input).Error; err != nil {
		// 当遇到两人同时注册一个用户名时可能出现并发问题,这时GORM会报ErrDuplicatedKey,我们可以在连接数据库时开启TranslateError把驱动错误(1062)转为GORM错误
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "该用户名已被占用"})
			return
		}
		log.Printf("failed to insert data to database, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"msg": "注册成功!"})
}

// Login 存储登录逻辑
func Login(ctx *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		log.Printf("failed to login, error = %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	var user models.User

	// 验证用户是否存在
	if err := global.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
			return
		}
		log.Printf("failed to login, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	if !utils.CheckPassWord(input.Password, user.Password) {
		log.Printf("failed to login, error = password error")
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	token, err := utils.GetToken(user.Username, user.ID, user.TokenVersion)
	if err != nil {
		log.Printf("failed to generate token, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func Logout(ctx *gin.Context) {
	userID := ctx.GetUint("user_id")
	result := global.DB.Model(&models.User{}).Where("id = ?", userID).UpdateColumn("token_version", gorm.Expr("token_version + 1"))
	if result.Error != nil {
		log.Printf("failed to logout, error = %v", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}
	// 查看更新行数
	if result.RowsAffected == 0 {
		// 中间件已确认用户存在，走到这里说明数据异常
		log.Printf("failed to logout, error = user not found, user_id = %d", userID)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "登录失效,请重新登录"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"msg": "登出成功"})
}

func GetProfile(ctx *gin.Context) {
	user := ctx.MustGet("user").(models.User)

	ctx.JSON(http.StatusOK, gin.H{"msg": "查询成功", "user": gin.H{"id": user.ID, "username": user.Username, "created_at": user.CreatedAt}})
}

func UpdateProfile(ctx *gin.Context) {
	var update struct {
		Username     string `json:"username"`
		OldPassworld string `json:"old_password"`
		Password     string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&update); err != nil {
		log.Printf("failed to generate token, error = %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	if update.Password == "" && update.Username == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	// 查找用户
	userID := ctx.GetUint("user_id")
	user := ctx.MustGet("user").(models.User)

	// 如果有新密码
	if update.Password != "" {
		if update.OldPassworld == "" {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "请输入原密码"})
			return
		}
		if len(update.Password) < 6 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码至少6位"})
			return
		}
		if !utils.CheckPassWord(update.OldPassworld, user.Password) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "原密码错误"})
			return
		}

		// 将密码加密
		hashedPwd, err := utils.HashPwd(update.Password)
		if err != nil {
			log.Printf("failed to hash pwd, error = %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
			return
		}
		// 修改密码为加密后的
		user.Password = hashedPwd
		user.TokenVersion++
	}

	if update.Username != "" {
		// 检测用户是否被占用
		var count int64
		if err := global.DB.Model(&models.User{}).Where("username = ? AND id != ?", update.Username, userID).Count(&count).Error; err != nil {
			log.Printf("failed to update user, error = %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
			return
		}
		if count > 0 {
			ctx.JSON(http.StatusConflict, gin.H{"error": "该用户名已被占用"})
			return
		}
		// 更新用户信息
		user.Username = update.Username
	}

	if err := global.DB.Save(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "该用户名已被占用"})
			return
		}
		log.Printf("failed to update, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "修改成功", "user": gin.H{"id": user.ID, "username": user.Username, "created_at": user.CreatedAt}})
}
