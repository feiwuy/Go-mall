// Package controllers storages the program controller
package controllers

import (
	"errors"
	"net/http"

	"gomall/errx"
	"gomall/global"
	"gomall/models"
	"gomall/response"
	"gomall/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Register 存储注册逻辑
func Register(ctx *gin.Context) {
	var user models.User

	// 绑定数据给User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		reportError(ctx, errx.ErrBadRequest, err)
		return
	}

	if user.Username == "" {
		reportError(ctx, errx.ErrBadRequest, errors.New("username is empty"), "用户名不能为空")
		return
	}
	if len(user.Password) < 6 {
		reportError(ctx, errx.ErrBadRequest, errors.New("password is too short"), "密码至少6位")
		return
	}

	// 判断用户名是否被注册
	var Count int64
	if err := global.DB.Model(&models.User{}).Where("username = ?", user.Username).Count(&Count).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}
	if Count > 0 {
		reportError(ctx, errx.ErrConflict, errors.New("username already exists"), "该用户名已被占用")
		return
	}

	// 将密码加密
	hashedPwd, err := utils.HashPwd(user.Password)
	if err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	// 修改密码为加密后的
	user.Password = hashedPwd

	// 插入数据
	if err := global.DB.Create(&user).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	response.Message(ctx, http.StatusCreated, "注册成功!")
}

// Login 存储登录逻辑
func Login(ctx *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		reportError(ctx, errx.ErrBadRequest, err)
		return
	}

	var user models.User

	// 验证用户是否存在
	if err := global.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			reportError(ctx, errx.ErrUnauthorized, err, "用户名或密码错误")
			return
		}
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	if !utils.CheckPassWord(input.Password, user.Password) {
		reportError(ctx, errx.ErrUnauthorized, errors.New("invalid username or password"), "用户名或密码错误")
		return
	}

	token, err := utils.GetToken(user.Username, user.ID, user.TokenVersion)
	if err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	response.Success(ctx, http.StatusOK, "登录成功", gin.H{"token": token})
}

func Logout(ctx *gin.Context) {
	userID := ctx.GetUint("user_id")
	result := global.DB.Model(&models.User{}).Where("id = ?", userID).UpdateColumn("token_version", gorm.Expr("token_version + 1"))
	if result.Error != nil {
		reportError(ctx, errx.ErrInternal, result.Error)
		return
	}
	// 查看更新行数
	if result.RowsAffected == 0 {
		// 中间件已确认用户存在，走到这里说明数据异常
		reportError(ctx, errx.ErrUnauthorized, errors.New("user session is invalid"), "登录失效,请重新登录")
		return
	}
	response.Message(ctx, http.StatusOK, "登出成功")
}

func GetProfile(ctx *gin.Context) {
	user := ctx.MustGet("user").(models.User)

	response.Success(ctx, http.StatusOK, "查询成功", gin.H{"user": gin.H{"id": user.ID, "username": user.Username, "created_at": user.CreatedAt}})
}

func UpdateProfile(ctx *gin.Context) {
	var update struct {
		Username     string `json:"username"`
		OldPassworld string `json:"old_password"`
		Password     string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&update); err != nil {
		reportError(ctx, errx.ErrBadRequest, err)
		return
	}

	if update.OldPassworld == "" {
		reportError(ctx, errx.ErrBadRequest, errors.New("old password is empty"), "请输入原密码")
		return
	}

	if update.Username == "" {
		reportError(ctx, errx.ErrBadRequest, errors.New("username is empty"), "用户名不能为空")
		return
	}

	if len(update.Password) < 6 {
		reportError(ctx, errx.ErrBadRequest, errors.New("password is too short"), "密码至少6位")
		return
	}

	userID := ctx.GetUint("user_id")

	// 检测用户是否被占用
	var count int64
	if err := global.DB.Model(&models.User{}).Where("username = ? AND id != ?", update.Username, userID).Count(&count).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}
	if count > 0 {
		reportError(ctx, errx.ErrConflict, errors.New("username already exists"), "该用户名已被占用")
		return
	}

	// 查找用户
	user := ctx.MustGet("user").(models.User)

	if !utils.CheckPassWord(update.OldPassworld, user.Password) {
		reportError(ctx, errx.ErrForbidden, errors.New("incorrect old password"), "原密码错误")
		return
	}

	// 将密码加密
	hashedPwd, err := utils.HashPwd(update.Password)
	if err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	// 更新用户信息
	user.Username = update.Username
	// 修改密码为加密后的
	user.Password = hashedPwd
	user.TokenVersion++

	if err := global.DB.Save(&user).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	response.Success(ctx, http.StatusOK, "修改成功", gin.H{"user": gin.H{"id": user.ID, "username": user.Username, "created_at": user.CreatedAt}})
}
