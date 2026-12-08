package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gomall/errx"
	"gomall/global"
	"gomall/models"
	"gomall/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TodoResponse struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Completed bool       `json:"completed"`
	Deadline  *time.Time `json:"deadline"`
	CreatedAt time.Time  `json:"created_at"`
}

func GetResponseTodo(todo models.TodoList) TodoResponse {
	return TodoResponse{
		ID:        todo.ID,
		Title:     todo.Title,
		Content:   todo.Content,
		Completed: todo.Completed,
		Deadline:  todo.Deadline,
		CreatedAt: todo.CreatedAt,
	}
}

// CreateTodo 给用户创建一个todo
func CreateTodo(ctx *gin.Context) {
	var input struct {
		Title     string     `json:"title" binding:"required"`
		Content   string     `json:"content"`
		Completed bool       `json:"completed"`
		Deadline  *time.Time `json:"deadline"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		reportError(ctx, errx.ErrBadRequest, err)
		return
	}

	todo := models.TodoList{
		Title:     input.Title,
		Content:   input.Content,
		Completed: input.Completed,
		Deadline:  input.Deadline,
		UserID:    ctx.GetUint("user_id"),
	}

	// 给对应用户新建todo
	if err := global.DB.Create(&todo).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	todoResponse := GetResponseTodo(todo)

	response.Success(ctx, http.StatusCreated, "创建成功", gin.H{"todo": todoResponse})
}

func GetTodos(ctx *gin.Context) {
	var completed *bool // 设置为*bool防止bool初始化为false
	if raw := ctx.Query("completed"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			reportError(ctx, errx.ErrBadRequest, err)
			return
		}
		completed = &v
	}

	// 白名单
	sortable := map[string]string{
		"created_at": "created_at",
		"deadline":   "deadline",
	}
	// 排序方式
	column := sortable["created_at"]
	if sortKey := ctx.Query("sort"); sortKey != "" {
		c, ok := sortable[sortKey]
		if !ok {
			reportError(ctx, errx.ErrBadRequest, errors.New("invalid request"))
			return
		}
		column = c
	}

	// 如何排序
	order := strings.ToLower(ctx.Query("order"))
	if order == "" {
		order = "desc" // 降序
	}
	if order != "asc" && order != "desc" {
		reportError(ctx, errx.ErrBadRequest, errors.New("invalid request"))
		return
	}

	page := 1
	if raw := ctx.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 1000 {
			if err == nil {
				err = errors.New("page must be between 1 and 1000")
			}
			reportError(ctx, errx.ErrBadRequest, err)
			return
		}
		page = n
	}
	size := 0 // 0 = 不分页
	if raw := ctx.Query("size"); raw != "" {
		s, err := strconv.Atoi(raw)
		if err != nil || s < 1 || s > 100 {
			if err == nil {
				err = errors.New("size must be between 1 and 100")
			}
			reportError(ctx, errx.ErrBadRequest, err)
			return
		}
		size = s
	}

	// 构建查询构造器db, 不执行SQL, 只记录条件
	db := global.DB.Model(&models.TodoList{}).Where("user_id = ?", ctx.GetUint("user_id"))
	if completed != nil {
		db = db.Where("completed = ?", *completed)
	}

	var total int64
	if size > 0 {
		// 用session克隆一份statement记录count
		if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			reportError(ctx, errx.ErrInternal, err)
			return
		}
	}

	// db = 条件, query = 条件 + 排序 + 分页
	query := db
	if column == "deadline" {
		query = query.Order("deadline IS NULL ASC, deadline " + order + ", id " + order)
	} else {
		query = query.Order("created_at " + order + ", id " + order)
	}
	if size > 0 {
		query = query.Offset((page - 1) * size).Limit(size)
	}

	todos := make([]models.TodoList, 0)
	if err := query.Find(&todos).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}
	if size == 0 {
		// 不分页时total=len(todos)
		total = int64(len(todos))
	}

	todosResponse := make([]TodoResponse, len(todos))
	for i, val := range todos {
		todosResponse[i] = GetResponseTodo(val)
	}

	response.Success(ctx, http.StatusOK, "获取成功", gin.H{"todos": todosResponse, "total": total, "page": page, "size": size})
}

func GetTodoByID(ctx *gin.Context) {
	var todo models.TodoList
	id := ctx.Param("id")

	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			reportError(ctx, errx.ErrNotFound, err)
			return
		}
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	todoResponse := GetResponseTodo(todo)

	response.Success(ctx, http.StatusOK, "获取成功", gin.H{"todo": todoResponse})
}

func UpdateTodo(ctx *gin.Context) {
	type Update struct {
		Title     string     `json:"title" binding:"required"`
		Content   string     `json:"content"`
		Completed bool       `json:"completed"`
		Deadline  *time.Time `json:"deadline"`
	}
	var update Update

	id := ctx.Param("id")

	var todo models.TodoList
	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			reportError(ctx, errx.ErrNotFound, err)
			return
		}
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	if err := ctx.ShouldBindJSON(&update); err != nil {
		reportError(ctx, errx.ErrBadRequest, err)
		return
	}

	todo.Title = update.Title
	todo.Content = update.Content
	todo.Completed = update.Completed
	todo.Deadline = update.Deadline

	if err := global.DB.Save(&todo).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	response.Message(ctx, http.StatusOK, "更新成功")
}

func DelTodo(ctx *gin.Context) {
	var todo models.TodoList
	id := ctx.Param("id")

	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			reportError(ctx, errx.ErrNotFound, err)
			return
		}
		reportError(ctx, errx.ErrInternal, err)
		return
	}

	if err := global.DB.Delete(&todo).Error; err != nil {
		reportError(ctx, errx.ErrInternal, err)
		return
	}
	response.Message(ctx, http.StatusOK, "删除成功")
}
