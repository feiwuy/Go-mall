package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gomall/config"
	"gomall/global"
	"gomall/response"
	"gomall/routers"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/stretchr/testify/assert"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func TestMain(m *testing.M) {
	// 抑制调试输出
	gin.SetMode(gin.TestMode)
	config.InitConfig()
	config.AppConfig.DataBase.Name = "go_mall_test_db" // 切测试库
	config.InitDB()
	os.Exit(m.Run())
}

// RegisterTest 注册模块
func RegisterTest(t *testing.T, username, password string, code int) {
	router := routers.SetUpRouter()
	body := fmt.Sprintf(`{"username":%q, "password":%q}`, username, password)

	// 注册逻辑
	req, _ := http.NewRequest("POST", "/api/users", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code, "body=%s", w.Body.String())
	var resp map[string]any
	switch code {
	case http.StatusCreated:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "注册成功!", resp["message"])
	case http.StatusConflict:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "该用户名已被占用", resp["message"])
	case http.StatusBadRequest:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		if username == "" {
			assert.Equal(t, "用户名不能为空", resp["message"])
		} else if len(password) < 6 {
			assert.Equal(t, "密码至少6位", resp["message"])
		} else {
			assert.Equal(t, "Bad request", resp["message"])
		}
	}
}

// LoginTest 登录模块
func LoginTest(t *testing.T, username, password string, code int) string {
	router := routers.SetUpRouter()

	// %q自带双引号
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	req, _ := http.NewRequest("POST", "/api/users/login", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)
	var resp map[string]any
	// 不同状态码有不同的测试流程
	switch code {
	case http.StatusOK:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		data, ok := resp["data"].(map[string]any)
		if !ok {
			t.Fatal("登录成功但未返回data")
		}
		token, ok := data["token"].(string)
		if !ok || token == "" {
			t.Fatal("登录成功但未返回token")
		}
		return token
	case http.StatusUnauthorized:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "用户名或密码错误", resp["message"])
	case http.StatusBadRequest:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Bad request", resp["message"])
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
	return ""
}

func LogoutTest(t *testing.T, token string, code int) {
	router := routers.SetUpRouter()

	req, _ := http.NewRequest("GET", "/api/users/logout", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)
	var resp map[string]any
	switch code {
	case http.StatusOK:
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "登出成功", resp["message"])
	case http.StatusUnauthorized:
		if token == "" {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "Missing Authorization Header", resp["message"])
		} else {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "invalid token", resp["message"])
		}
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
}

// 用户测试
// 包括: 注册成功, 注册错误, 登录错误, 成功登录
func TestUserOption(t *testing.T) {
	// 存放本轮测试使用的信息
	user := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}

	// 注册测试
	RegisterTest(t, "", user.Password, http.StatusBadRequest)
	RegisterTest(t, user.Username, "1234", http.StatusBadRequest)
	// 成功注册
	RegisterTest(t, user.Username, user.Password, http.StatusCreated)
	// 用户名被占用
	RegisterTest(t, user.Username, user.Password, http.StatusConflict)

	// 登录测试
	LoginTest(t, user.Username+"test", user.Password, http.StatusUnauthorized)
	LoginTest(t, user.Username, user.Password+"test", http.StatusUnauthorized)
	// 成功登录
	token := LoginTest(t, user.Username, user.Password, http.StatusOK)

	// 登出测试
	LogoutTest(t, "", http.StatusUnauthorized)
	LogoutTest(t, token+"1", http.StatusUnauthorized)
	LogoutTest(t, token, http.StatusOK)
	ProfileGetTest(t, user.Username, user.Password, http.StatusUnauthorized, token)
	token = LoginTest(t, user.Username, user.Password, http.StatusOK)
	ProfileGetTest(t, user.Username, user.Password, http.StatusOK, token)
}

func ProfileGetTest(t *testing.T, username, password string, code int, token string) {
	router := routers.SetUpRouter()

	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	req, _ := http.NewRequest("GET", "/api/users", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "查询成功", resp["message"])
	case http.StatusUnauthorized:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		if token == "" {
			assert.Equal(t, "Missing Authorization Header", resp["message"])
		} else {
			assert.Equal(t, "invalid token", resp["message"])
		}
	}
}

// ProfileUpdateTest 修改模块
func ProfileUpdateTest(t *testing.T, username, password, oldPassword string, code int, token string) {
	router := routers.SetUpRouter()

	body := fmt.Sprintf(`{"username":%q,"old_password":%q,"password":%q}`, username, oldPassword, password)
	req, _ := http.NewRequest("PATCH", "/api/users", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "修改成功", resp["message"])
	case http.StatusConflict:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "该用户名已被占用", resp["message"])
	case http.StatusBadRequest:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		if username == "" {
			assert.Equal(t, "用户名不能为空", resp["message"])
		} else if len(password) < 6 {
			assert.Equal(t, "密码至少6位", resp["message"])
		} else {
			assert.Equal(t, "Bad request", resp["message"])
		}
	case http.StatusForbidden:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "原密码错误", resp["message"])
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
}

// TestProfile
// 包括: 查看资料, 未登录访问, 修改用户名和密码, 旧密码失效, 新密码成功
func TestProfile(t *testing.T) {
	// 存放本轮测试使用的信息
	user := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}
	other := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}

	// user注册
	RegisterTest(t, user.Username, user.Password, http.StatusCreated)
	token := LoginTest(t, user.Username, user.Password, http.StatusOK)

	// 查看资料
	ProfileGetTest(t, user.Username, user.Username, http.StatusUnauthorized, "")
	// 过期token测试
	tokenTest := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "whatever",
		"userID":   uint(1),
		"exp":      time.Now().Add(-time.Hour).Unix(),
	})
	signed, err := tokenTest.SignedString([]byte(config.AppConfig.App.JwtSecret))
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	tokenNew := "Bearer " + signed
	ProfileGetTest(t, user.Username, user.Username, http.StatusUnauthorized, tokenNew)
	ProfileGetTest(t, user.Username, user.Username, http.StatusOK, token)

	// 新用户名和密码
	usernameNew := fmt.Sprintf(`{"username":"test_%d"}`, time.Now().UnixNano())
	passwordNew := "test_new"

	// other注册
	RegisterTest(t, other.Username, other.Password, http.StatusCreated)

	// 更新账号密码
	ProfileUpdateTest(t, "", passwordNew, user.Password, http.StatusBadRequest, token)
	ProfileUpdateTest(t, usernameNew, "1234", user.Password, http.StatusBadRequest, token)
	ProfileUpdateTest(t, "", "1234", user.Password, http.StatusBadRequest, token)
	ProfileUpdateTest(t, other.Username, user.Password, user.Password, http.StatusConflict, token)
	ProfileUpdateTest(t, usernameNew, passwordNew, user.Password+"1", http.StatusForbidden, token)
	// 原密码错时不能改动任何数据：旧用户名+旧密码仍可登录。
	LoginTest(t, user.Username, user.Password, http.StatusOK)
	ProfileUpdateTest(t, usernameNew, passwordNew, user.Password, http.StatusOK, token)

	// 旧密码失效
	LoginTest(t, user.Username, user.Password, http.StatusUnauthorized)
	// 新密码成功
	LoginTest(t, usernameNew, passwordNew, http.StatusOK)
	// 改密后旧 token 作废（后端 token_version + 1）
	ProfileGetTest(t, usernameNew, passwordNew, http.StatusUnauthorized, token)
}

type Todo struct {
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Completed bool       `json:"completed"`
	Deadline  *time.Time `json:"deadline"`
}

type TodoResp struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Completed bool       `json:"completed"`
	Deadline  *time.Time `json:"deadline"`
	CreatedAt time.Time  `json:"created_at"`
}

type TodoCreateResp struct {
	Todo TodoResp `json:"todo"`
}

type TodoListResp struct {
	Todos []TodoResp `json:"todos"`
	Total int        `json:"total"`
	Page  int        `json:"page"`
	Size  int        `json:"size"`
}

func TodoCreateTest(t *testing.T, token string, code int, todo Todo) string {
	router := routers.SetUpRouter()

	body, err := json.Marshal(todo)
	assert.NoError(t, err)
	req, _ := http.NewRequest("POST", "/api/todos", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusCreated:
		var resp response.Response[TodoCreateResp]
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, code, resp.Code)
		assert.Equal(t, "创建成功", resp.Message)
		return fmt.Sprintf("%d", resp.Data.Todo.ID)
	case http.StatusBadRequest:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Bad request", resp["message"])
	case http.StatusUnauthorized:
		var resp map[string]any
		if token == "" {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "Missing Authorization Header", resp["message"])
		} else {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "invalid token", resp["message"])
		}
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
	return ""
}

func RawBodyTest(t *testing.T, method, url, token, body string, code int) {
	router := routers.SetUpRouter()

	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code, w.Body.String())
}

func TodoReadQueryTest(t *testing.T, token, query string, code int) []TodoResp {
	router := routers.SetUpRouter()

	url := "/api/todos" + query
	req, _ := http.NewRequest("GET", url, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp response.Response[TodoListResp]
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, code, resp.Code)
		assert.Equal(t, "获取成功", resp.Message)
		return resp.Data.Todos
	case http.StatusBadRequest:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Bad request", resp["message"])
	case http.StatusUnauthorized:
		var resp map[string]any
		if token == "" {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "Missing Authorization Header", resp["message"])
		} else {
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "invalid token", resp["message"])
		}
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
	return nil
}

func TodoDeleteTest(t *testing.T, token, id string, code int) {
	router := routers.SetUpRouter()

	url := fmt.Sprintf("/api/todos/%s", id)
	req, _ := http.NewRequest("DELETE", url, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "删除成功", resp["message"])
	case http.StatusNotFound:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Resource not found", resp["message"])
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
}

func TodoUpdateTest(t *testing.T, token, id string, code int, todo Todo) {
	router := routers.SetUpRouter()

	url := fmt.Sprintf("/api/todos/%s", id)
	body, err := json.Marshal(todo)
	assert.NoError(t, err)
	req, _ := http.NewRequest("PATCH", url, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "更新成功", resp["message"])
	case http.StatusNotFound:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Resource not found", resp["message"])
	case http.StatusBadRequest:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Bad request", resp["message"])
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
}

func TodoReadTest(t *testing.T, id, token string, code int) {
	router := routers.SetUpRouter()

	url := fmt.Sprintf("/api/todos/%s", id)
	req, _ := http.NewRequest("GET", url, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, code, w.Code)

	switch code {
	case http.StatusOK:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "获取成功", resp["message"])
	case http.StatusNotFound:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Resource not found", resp["message"])
	case http.StatusInternalServerError:
		var resp map[string]any
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "Internal server error", resp["message"])
	}
}

// TestTodo
// 包括: Todo的CRUD
func TestTodo(t *testing.T) {
	// 存放本轮测试使用的信息
	user := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}
	RegisterTest(t, user.Username, user.Password, http.StatusCreated)
	token := LoginTest(t, user.Username, user.Password, http.StatusOK)
	other := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}
	RegisterTest(t, other.Username, other.Password, http.StatusCreated)
	tokenOther := LoginTest(t, other.Username, other.Password, http.StatusOK)

	// 创建初始化todo
	todo := Todo{
		Title:     "test",
		Content:   "test_content",
		Completed: false,
		Deadline:  nil,
	}

	// 创建todo
	TodoCreateTest(t, "", http.StatusUnauthorized, todo)
	TodoCreateTest(t, "1", http.StatusUnauthorized, todo)
	var FakeTodo Todo
	TodoCreateTest(t, token, http.StatusBadRequest, FakeTodo)
	id := TodoCreateTest(t, token, http.StatusCreated, todo)
	assert.NotEqual(t, "", id)

	// 测试不完整的body
	RawBodyTest(t, "POST", "/api/todos", token, "", http.StatusBadRequest)
	RawBodyTest(t, "POST", "/api/todos", token, `{"title":`, http.StatusBadRequest)
	RawBodyTest(t, "POST", "/api/todos", token, `{"title":"a","deadline":"1314-1314-521"}`, http.StatusBadRequest)
	RawBodyTest(t, "PATCH", "/api/todos/"+id, token, `{"title":`, http.StatusBadRequest)
	RawBodyTest(t, "POST", "/api/users", "", `{"username":`, http.StatusBadRequest)

	// 三个不同截止时间
	now := time.Now()
	todo.Deadline = &now
	TodoCreateTest(t, token, http.StatusCreated, todo)
	pre := now.Add(-24 * time.Hour)
	todo.Deadline = &pre
	TodoCreateTest(t, token, http.StatusCreated, todo)
	after := now.Add(24 * time.Hour)
	todo.Deadline = &after
	TodoCreateTest(t, token, http.StatusCreated, todo)

	// 读取todo
	TodoReadTest(t, id, tokenOther, http.StatusNotFound)
	TodoReadTest(t, "fakeID", token, http.StatusNotFound)
	TodoReadTest(t, id, "", http.StatusUnauthorized)
	TodoReadTest(t, id, token, http.StatusOK)
	TodoReadQueryTest(t, "", "", http.StatusUnauthorized)
	TodoReadQueryTest(t, token, "", http.StatusOK)

	// 代办筛选
	TodoReadQueryTest(t, token, "?completed=true", http.StatusOK)
	TodoReadQueryTest(t, token, "?completed=false", http.StatusOK)
	TodoReadQueryTest(t, token, "?completed=abc", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?completed=", http.StatusOK)
	// 代办排序
	TodoReadQueryTest(t, token, "?sort=created_at&order=asc", http.StatusOK)
	TodoReadQueryTest(t, token, "?sort=created_at&order=desc", http.StatusOK)
	TodoReadQueryTest(t, token, "?sort=deadline&order=asc", http.StatusOK)
	TodoReadQueryTest(t, token, "?sort=deadline&order=desc", http.StatusOK)
	TodoReadQueryTest(t, token, "?sort=id&order=desc", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?sort=id%3BDROP", http.StatusBadRequest) // %3B表示;
	TodoReadQueryTest(t, token, "?order=up", http.StatusBadRequest)
	// 分页
	TodoReadQueryTest(t, token, "?size=2&page=1", http.StatusOK)
	TodoReadQueryTest(t, token, "?size=2&page=0", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?size=2&page=100", http.StatusOK)
	TodoReadQueryTest(t, token, "?size=2&page=10000", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?page=101", http.StatusOK)
	TodoReadQueryTest(t, token, "?page=0", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?page=-1", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?page=abc", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?size=101", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?size=0", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?size=-1", http.StatusBadRequest)
	TodoReadQueryTest(t, token, "?size=abc", http.StatusBadRequest)
	// 组合
	TodoReadQueryTest(t, token, "?completed=false&sort=deadline&order=asc&size=2&page=1", http.StatusOK)

	// 更新后的todo
	todoNew := Todo{
		Title:     "test2",
		Content:   "test_content2",
		Completed: true,
	}

	// 更新todo
	TodoUpdateTest(t, token, id+"1", http.StatusNotFound, todoNew)
	TodoUpdateTest(t, token+"1", id, http.StatusUnauthorized, todoNew)
	TodoUpdateTest(t, tokenOther, id, http.StatusNotFound, todoNew)
	TodoUpdateTest(t, token, id, http.StatusOK, todoNew)
	TodoReadTest(t, id, token, http.StatusOK)

	// 删除todo
	TodoDeleteTest(t, token, id+"1", http.StatusNotFound)
	TodoDeleteTest(t, token+"1", id, http.StatusUnauthorized)
	TodoDeleteTest(t, token, "fakeID", http.StatusNotFound)
	TodoDeleteTest(t, tokenOther, id, http.StatusNotFound)
	TodoDeleteTest(t, token, id, http.StatusOK)
	TodoReadTest(t, id, token, http.StatusNotFound)
	TodoDeleteTest(t, token, id, http.StatusNotFound)
}

func TestDBFailure(t *testing.T) {
	user := User{
		Username: fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Password: "123456",
	}
	RegisterTest(t, user.Username, user.Password, http.StatusCreated)
	token := LoginTest(t, user.Username, user.Password, http.StatusOK)

	todo := Todo{
		Title:     "test_title",
		Content:   "test_content",
		Completed: false,
	}

	// 临时把 todo 表改名，业务 SQL 必失败，但 users 表正常
	global.DB.Exec("RENAME TABLE todo_lists TO todo_lists_backup")
	defer global.DB.Exec("RENAME TABLE todo_lists_backup TO todo_lists")

	TodoReadQueryTest(t, token, "", http.StatusInternalServerError)
	TodoCreateTest(t, token, http.StatusInternalServerError, todo)
}
