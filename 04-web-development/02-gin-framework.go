package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 用户结构体
type User struct {
	ID        int       `json:"id" binding:"required"`
	Name      string    `json:"name" binding:"required,min=2,max=50"`
	Email     string    `json:"email" binding:"required,email"`
	Age       int       `json:"age" binding:"min=1,max=120"`
	CreatedAt time.Time `json:"created_at"`
}

// 响应结构体
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 简单的内存数据存储
var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 25, CreatedAt: time.Now()},
	{ID: 2, Name: "Bob", Email: "bob@example.com", Age: 30, CreatedAt: time.Now()},
	{ID: 3, Name: "Charlie", Email: "charlie@example.com", Age: 35, CreatedAt: time.Now()},
}

var nextID = 4

// 成功响应
func successResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// 错误响应
func errorResponse(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    code,
		Message: message,
	})
}

// 日志中间件
func loggerMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// CORS 中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

// 认证中间件（简单示例）
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		// 简单的 token 验证
		if token == "" {
			errorResponse(c, http.StatusUnauthorized, "缺少认证令牌")
			c.Abort()
			return
		}

		if token != "Bearer valid-token" {
			errorResponse(c, http.StatusUnauthorized, "无效的认证令牌")
			c.Abort()
			return
		}

		// 设置用户信息到上下文
		c.Set("userID", 1)
		c.Set("userName", "admin")
		c.Next()
	}
}

// 限流中间件（简单示例）
func rateLimitMiddleware() gin.HandlerFunc {
	// 简单的内存限流器
	requests := make(map[string][]time.Time)

	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		// 清理过期的请求记录
		if times, exists := requests[clientIP]; exists {
			var validTimes []time.Time
			for _, t := range times {
				if now.Sub(t) < time.Minute {
					validTimes = append(validTimes, t)
				}
			}
			requests[clientIP] = validTimes
		}

		// 检查请求频率
		if len(requests[clientIP]) >= 60 { // 每分钟最多 60 次请求
			errorResponse(c, http.StatusTooManyRequests, "请求过于频繁")
			c.Abort()
			return
		}

		// 记录当前请求
		requests[clientIP] = append(requests[clientIP], now)
		c.Next()
	}
}

// 首页
func indexHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message":   "欢迎使用 Gin 框架 API",
		"version":   "1.0.0",
		"timestamp": time.Now().Unix(),
		"endpoints": []string{
			"GET /users - 获取用户列表",
			"POST /users - 创建用户",
			"GET /users/:id - 获取指定用户",
			"PUT /users/:id - 更新用户",
			"DELETE /users/:id - 删除用户",
		},
	})
}

// 获取用户列表
func getUsersHandler(c *gin.Context) {
	// 支持分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// 支持搜索
	search := c.Query("search")

	var filteredUsers []User
	for _, user := range users {
		if search == "" ||
			strings.Contains(strings.ToLower(user.Name), strings.ToLower(search)) ||
			strings.Contains(strings.ToLower(user.Email), strings.ToLower(search)) {
			filteredUsers = append(filteredUsers, user)
		}
	}

	// 简单分页
	start := (page - 1) * limit
	end := start + limit

	if start > len(filteredUsers) {
		start = len(filteredUsers)
	}
	if end > len(filteredUsers) {
		end = len(filteredUsers)
	}

	result := filteredUsers[start:end]

	successResponse(c, gin.H{
		"users": result,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": len(filteredUsers),
		},
	})
}

// 获取指定用户
func getUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}

	for _, user := range users {
		if user.ID == id {
			successResponse(c, user)
			return
		}
	}

	errorResponse(c, http.StatusNotFound, "用户不存在")
}

// 创建用户
func createUserHandler(c *gin.Context) {
	var newUser User

	// 绑定和验证 JSON 数据
	if err := c.ShouldBindJSON(&newUser); err != nil {
		errorResponse(c, http.StatusBadRequest, "数据验证失败: "+err.Error())
		return
	}

	// 检查邮箱是否已存在
	for _, user := range users {
		if user.Email == newUser.Email {
			errorResponse(c, http.StatusConflict, "邮箱已存在")
			return
		}
	}

	// 设置 ID 和创建时间
	newUser.ID = nextID
	nextID++
	newUser.CreatedAt = time.Now()

	// 添加到用户列表
	users = append(users, newUser)

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "用户创建成功",
		Data:    newUser,
	})
}

// 更新用户
func updateUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}

	// 查找用户
	userIndex := -1
	for i, user := range users {
		if user.ID == id {
			userIndex = i
			break
		}
	}

	if userIndex == -1 {
		errorResponse(c, http.StatusNotFound, "用户不存在")
		return
	}

	var updateData User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		errorResponse(c, http.StatusBadRequest, "数据验证失败: "+err.Error())
		return
	}

	// 检查邮箱冲突
	for i, user := range users {
		if i != userIndex && user.Email == updateData.Email {
			errorResponse(c, http.StatusConflict, "邮箱已存在")
			return
		}
	}

	// 更新用户信息
	users[userIndex].Name = updateData.Name
	users[userIndex].Email = updateData.Email
	users[userIndex].Age = updateData.Age

	successResponse(c, users[userIndex])
}

// 删除用户
func deleteUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}

	// 查找并删除用户
	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			successResponse(c, gin.H{"message": "用户删除成功"})
			return
		}
	}

	errorResponse(c, http.StatusNotFound, "用户不存在")
}

// 健康检查
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

// 受保护的路由示例
func protectedHandler(c *gin.Context) {
	userID, _ := c.Get("userID")
	userName, _ := c.Get("userName")

	c.JSON(http.StatusOK, gin.H{
		"message":  "这是受保护的路由",
		"user_id":  userID,
		"username": userName,
	})
}

// 文件上传处理
func uploadHandler(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "文件上传失败: "+err.Error())
		return
	}

	// 检查文件大小（限制为 10MB）
	if file.Size > 10*1024*1024 {
		errorResponse(c, http.StatusBadRequest, "文件大小超过限制（10MB）")
		return
	}

	// 保存文件
	filename := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), file.Filename)
	if err := c.SaveUploadedFile(file, filename); err != nil {
		errorResponse(c, http.StatusInternalServerError, "文件保存失败: "+err.Error())
		return
	}

	successResponse(c, gin.H{
		"filename": filename,
		"size":     file.Size,
		"message":  "文件上传成功",
	})
}

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 实例
	r := gin.New()

	// 添加中间件
	r.Use(loggerMiddleware())
	r.Use(gin.Recovery())
	r.Use(corsMiddleware())
	r.Use(rateLimitMiddleware())

	// 基本路由
	r.GET("/", indexHandler)
	r.GET("/health", healthHandler)

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 用户相关路由
		users := api.Group("/users")
		{
			users.GET("", getUsersHandler)
			users.POST("", createUserHandler)
			users.GET("/:id", getUserHandler)
			users.PUT("/:id", updateUserHandler)
			users.DELETE("/:id", deleteUserHandler)
		}

		// 受保护的路由
		protected := api.Group("/protected")
		protected.Use(authMiddleware())
		{
			protected.GET("/profile", protectedHandler)
		}

		// 文件上传
		api.POST("/upload", uploadHandler)
	}

	// 静态文件服务
	r.Static("/static", "./static")
	r.StaticFile("/favicon.ico", "./static/favicon.ico")

	fmt.Println("=== Gin 框架 Web 服务器 ===")
	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println()
	fmt.Println("可用的 API 端点:")
	fmt.Println("  GET    /                    - API 信息")
	fmt.Println("  GET    /health              - 健康检查")
	fmt.Println("  GET    /api/v1/users        - 获取用户列表")
	fmt.Println("  POST   /api/v1/users        - 创建用户")
	fmt.Println("  GET    /api/v1/users/:id    - 获取指定用户")
	fmt.Println("  PUT    /api/v1/users/:id    - 更新用户")
	fmt.Println("  DELETE /api/v1/users/:id    - 删除用户")
	fmt.Println("  GET    /api/v1/protected/profile - 受保护的路由")
	fmt.Println("  POST   /api/v1/upload       - 文件上传")
	fmt.Println()
	fmt.Println("测试命令:")
	fmt.Println("  curl http://localhost:8080/")
	fmt.Println("  curl http://localhost:8080/api/v1/users")
	fmt.Println("  curl -X POST http://localhost:8080/api/v1/users \\")
	fmt.Println("       -H 'Content-Type: application/json' \\")
	fmt.Println("       -d '{\"name\":\"Test\",\"email\":\"test@example.com\",\"age\":25}'")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
