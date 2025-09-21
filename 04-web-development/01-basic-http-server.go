package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 用户结构体
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// 简单的内存数据存储
var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com"},
	{ID: 2, Name: "Bob", Email: "bob@example.com"},
	{ID: 3, Name: "Charlie", Email: "charlie@example.com"},
}

// 基本的 Hello World 处理器
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World! 当前时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
}

// 处理根路径
func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Go HTTP 服务器</title>
    <meta charset="UTF-8">
</head>
<body>
    <h1>欢迎来到 Go HTTP 服务器</h1>
    <p>这是一个使用 Go 原生 net/http 包创建的服务器</p>
    <ul>
        <li><a href="/hello">Hello 页面</a></li>
        <li><a href="/users">用户列表 (JSON)</a></li>
        <li><a href="/user/1">获取用户 1</a></li>
        <li><a href="/about">关于页面</a></li>
        <li><a href="/time">当前时间</a></li>
    </ul>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// 获取所有用户
func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getUsersHandler(w, r)
	case http.MethodPost:
		createUserHandler(w, r)
	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// 获取用户列表
func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "编码错误", http.StatusInternalServerError)
		return
	}
}

// 创建新用户
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var newUser User

	// 读取请求体
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "读取请求体失败", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 解析 JSON
	if err := json.Unmarshal(body, &newUser); err != nil {
		http.Error(w, "JSON 解析失败", http.StatusBadRequest)
		return
	}

	// 生成新 ID
	newUser.ID = len(users) + 1
	users = append(users, newUser)

	// 返回创建的用户
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

// 处理单个用户
func userHandler(w http.ResponseWriter, r *http.Request) {
	// 从 URL 路径中提取用户 ID
	path := strings.TrimPrefix(r.URL.Path, "/user/")
	if path == r.URL.Path {
		http.Error(w, "无效的用户路径", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "无效的用户 ID", http.StatusBadRequest)
		return
	}

	// 查找用户
	for _, user := range users {
		if user.ID == userID {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "用户未找到", http.StatusNotFound)
}

// 关于页面处理器
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>关于 - Go HTTP 服务器</title>
    <meta charset="UTF-8">
</head>
<body>
    <h1>关于这个服务器</h1>
    <p>这是一个使用 Go 语言 net/http 包创建的基础 HTTP 服务器。</p>
    <h2>功能特性：</h2>
    <ul>
        <li>静态 HTML 页面服务</li>
        <li>JSON API 接口</li>
        <li>用户数据管理</li>
        <li>路由处理</li>
        <li>错误处理</li>
    </ul>
    <p><a href="/">返回首页</a></p>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// 时间处理器
func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	response := map[string]interface{}{
		"timestamp": now.Unix(),
		"datetime":  now.Format("2006-01-02 15:04:05"),
		"timezone":  now.Location().String(),
		"weekday":   now.Weekday().String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 演示不同的 HTTP 方法
func methodsHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"method": r.Method,
		"path":   r.URL.Path,
		"query":  r.URL.RawQuery,
	}

	switch r.Method {
	case http.MethodGet:
		response["message"] = "这是一个 GET 请求"
	case http.MethodPost:
		response["message"] = "这是一个 POST 请求"
	case http.MethodPut:
		response["message"] = "这是一个 PUT 请求"
	case http.MethodDelete:
		response["message"] = "这是一个 DELETE 请求"
	default:
		response["message"] = "未知的 HTTP 方法"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 处理查询参数
func queryHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	response := map[string]interface{}{
		"path":   r.URL.Path,
		"params": make(map[string][]string),
	}

	for key, values := range query {
		response["params"].(map[string][]string)[key] = values
	}

	// 特殊处理一些常见参数
	if name := query.Get("name"); name != "" {
		response["greeting"] = fmt.Sprintf("Hello, %s!", name)
	}

	if age := query.Get("age"); age != "" {
		if ageInt, err := strconv.Atoi(age); err == nil {
			response["age_info"] = fmt.Sprintf("你 %d 岁了", ageInt)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 处理表单数据
func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// 显示表单
		html := `
<!DOCTYPE html>
<html>
<head>
    <title>表单测试</title>
    <meta charset="UTF-8">
</head>
<body>
    <h1>表单提交测试</h1>
    <form method="POST" action="/form">
        <p>
            <label>姓名: <input type="text" name="name" required></label>
        </p>
        <p>
            <label>邮箱: <input type="email" name="email" required></label>
        </p>
        <p>
            <label>年龄: <input type="number" name="age" min="1" max="120"></label>
        </p>
        <p>
            <label>消息: <textarea name="message" rows="4" cols="50"></textarea></label>
        </p>
        <p>
            <button type="submit">提交</button>
        </p>
    </form>
    <p><a href="/">返回首页</a></p>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
		return
	}

	if r.Method == http.MethodPost {
		// 处理表单提交
		if err := r.ParseForm(); err != nil {
			http.Error(w, "表单解析失败", http.StatusBadRequest)
			return
		}

		response := map[string]interface{}{
			"method": r.Method,
			"form_data": map[string]string{
				"name":    r.FormValue("name"),
				"email":   r.FormValue("email"),
				"age":     r.FormValue("age"),
				"message": r.FormValue("message"),
			},
			"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
}

// 简单的日志中间件
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 调用下一个处理器
		next(w, r)

		// 记录请求信息
		duration := time.Since(start)
		log.Printf("%s %s %s %v", r.Method, r.URL.Path, r.RemoteAddr, duration)
	}
}

// 设置 CORS 头部
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// 健康检查处理器
func healthHandler(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"uptime":    time.Since(startTime).String(),
		"version":   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

var startTime = time.Now()

func main() {
	fmt.Println("=== Go HTTP 服务器学习 ===")

	// 注册路由和处理器
	http.HandleFunc("/", loggingMiddleware(rootHandler))
	http.HandleFunc("/hello", loggingMiddleware(corsMiddleware(helloHandler)))
	http.HandleFunc("/users", loggingMiddleware(corsMiddleware(usersHandler)))
	http.HandleFunc("/user/", loggingMiddleware(corsMiddleware(userHandler)))
	http.HandleFunc("/about", loggingMiddleware(aboutHandler))
	http.HandleFunc("/time", loggingMiddleware(corsMiddleware(timeHandler)))
	http.HandleFunc("/methods", loggingMiddleware(corsMiddleware(methodsHandler)))
	http.HandleFunc("/query", loggingMiddleware(corsMiddleware(queryHandler)))
	http.HandleFunc("/form", loggingMiddleware(formHandler))
	http.HandleFunc("/health", loggingMiddleware(corsMiddleware(healthHandler)))

	// 服务器配置
	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println("可用的路由:")
	fmt.Println("  GET  /           - 首页")
	fmt.Println("  GET  /hello      - Hello World")
	fmt.Println("  GET  /users      - 获取用户列表")
	fmt.Println("  POST /users      - 创建新用户")
	fmt.Println("  GET  /user/{id}  - 获取指定用户")
	fmt.Println("  GET  /about      - 关于页面")
	fmt.Println("  GET  /time       - 当前时间")
	fmt.Println("  *    /methods    - HTTP 方法测试")
	fmt.Println("  GET  /query      - 查询参数测试")
	fmt.Println("  GET  /form       - 表单页面")
	fmt.Println("  POST /form       - 表单提交")
	fmt.Println("  GET  /health     - 健康检查")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
