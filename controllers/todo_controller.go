package controllers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gomall/global"
	"gomall/models"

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
		log.Printf("failed to create TodoList, error = %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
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
		log.Printf("failed to create a todoList, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	todoResponse := GetResponseTodo(todo)

	ctx.JSON(http.StatusCreated, gin.H{"msg": "创建成功", "todo": todoResponse})
}

func GetTodos(ctx *gin.Context) {
	var completed *bool // 设置为*bool防止bool初始化为false
	if raw := ctx.Query("completed"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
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
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	page := 1
	if raw := ctx.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 1000 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
			return
		}
		page = n
	}
	size := 0 // 0 = 不分页
	if raw := ctx.Query("size"); raw != "" {
		s, err := strconv.Atoi(raw)
		if err != nil || s < 1 || s > 100 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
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
	if size >= 0 {
		// 用session克隆一份statement记录count
		if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			log.Printf("failed to get total page, error = %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
			return
		}
	}

	// db = 条件, query = 条件 + 排序 + 分页
	query := db
	if column == "deadline" {
		// deadline IS NULL 结果为 0/1 ,ASC 排序就是 0 在前, 1 在后
		query = query.Order("deadline IS NULL ASC, deadline " + order + ", id " + order)
	} else {
		query = query.Order("created_at " + order + ", id " + order)
	}
	// 不分页时默认size=50
	if size == 0 {
		size = 50
	}
	query = query.Offset((page - 1) * size).Limit(size)

	todos := make([]models.TodoList, 0)
	if err := query.Find(&todos).Error; err != nil {
		log.Printf("failed to get todos, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	todosResponse := make([]TodoResponse, len(todos))
	for i, val := range todos {
		todosResponse[i] = GetResponseTodo(val)
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "获取成功", "todos": todosResponse, "total": total, "page": page, "size": size})
}

func GetTodoByID(ctx *gin.Context) {
	var todo models.TodoList
	id := ctx.Param("id")

	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "不存在或无权访问"})
			return
		}
		log.Printf("failed to get todo, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	todoResponse := GetResponseTodo(todo)

	ctx.JSON(http.StatusOK, gin.H{"msg": "获取成功", "todo": todoResponse})
}

func UpdateTodo(ctx *gin.Context) {
	type Update struct {
		Title     *string         `json:"title" binding:"required"`
		Content   *string         `json:"content"`
		Completed *bool           `json:"completed"`
		Deadline  json.RawMessage `json:"deadline"`
	}
	var update Update

	id := ctx.Param("id")

	var todo models.TodoList
	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "不存在或无权访问"})
			return
		}
		log.Printf("failed to get todo, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	if err := ctx.ShouldBindJSON(&update); err != nil {
		log.Printf("failed to update todo, error = %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
		return
	}

	// 局部更新
	if update.Title != nil {
		if *update.Title == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
			return
		}
		todo.Title = *update.Title
	}
	if update.Content != nil {
		todo.Content = *update.Content
	}
	if update.Completed != nil {
		todo.Completed = *update.Completed
	}
	if update.Deadline != nil {
		// update.Deadline 是 json.RawMessage 类型,保留了 json 原始信息
		if string(update.Deadline) == "null" {
			todo.Deadline = nil
		} else {
			var deadline time.Time
			if err := json.Unmarshal(update.Deadline, &deadline); err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "非法请求"})
				return
			}
			todo.Deadline = &deadline
		}
	}

	if err := global.DB.Save(&todo).Error; err != nil {
		log.Printf("failed to update todo, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "更新成功"})
}

func DelTodo(ctx *gin.Context) {
	var todo models.TodoList
	id := ctx.Param("id")

	if err := global.DB.Where("user_id = ? AND id = ?", ctx.GetUint("user_id"), id).First(&todo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "不存在或无权访问"})
			return
		}
		log.Printf("failed to del todo, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}

	if err := global.DB.Delete(&todo).Error; err != nil {
		log.Printf("failed to del todo, error = %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误,请稍后再试"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
}
