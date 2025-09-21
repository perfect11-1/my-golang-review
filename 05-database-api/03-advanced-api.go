package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 数据库模型
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;size:50;not null" json:"username" validate:"required,min=3,max=50,alphanum"`
	Email     string         `gorm:"uniqueIndex;size:100;not null" json:"email" validate:"required,email"`
	Password  string         `gorm:"size:255;not null" json:"-" validate:"required,min=6"`
	FirstName string         `gorm:"size:50" json:"first_name" validate:"max=50"`
	LastName  string         `gorm:"size:50" json:"last_name" validate:"max=50"`
	Age       int            `gorm:"check:age > 0 AND age < 150" json:"age" validate:"min=1,max=149"`
	Status    string         `gorm:"size:20;default:active" json:"status" validate:"oneof=active inactive suspended"`
	Role      string         `gorm:"size:20;default:user" json:"role" validate:"oneof=user admin moderator"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Posts []Post `gorm:"foreignKey:AuthorID" json:"posts,omitempty"`
}

type Post struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"size:200;not null" json:"title" validate:"required,min=5,max=200"`
	Slug        string         `gorm:"uniqueIndex;size:250" json:"slug"`
	Content     string         `gorm:"type:text" json:"content" validate:"required,min=10"`
	Excerpt     string         `gorm:"size:500" json:"excerpt"`
	AuthorID    uint           `gorm:"not null;index" json:"author_id"`
	CategoryID  uint           `gorm:"index" json:"category_id" validate:"required"`
	Status      string         `gorm:"size:20;default:draft" json:"status" validate:"oneof=draft published archived"`
	Featured    bool           `gorm:"default:false" json:"featured"`
	ViewCount   int            `gorm:"default:0" json:"view_count"`
	LikeCount   int            `gorm:"default:0" json:"like_count"`
	PublishedAt *time.Time     `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Author   User     `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Category Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags     []Tag    `gorm:"many2many:post_tags;" json:"tags,omitempty"`
}

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;size:100;not null" json:"name" validate:"required,min=2,max=100"`
	Slug        string    `gorm:"uniqueIndex;size:120" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	Color       string    `gorm:"size:7;default:#007bff" json:"color" validate:"hexcolor"`
	PostCount   int       `gorm:"default:0" json:"post_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联
	Posts []Post `gorm:"foreignKey:CategoryID" json:"posts,omitempty"`
}

type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:50;not null" json:"name" validate:"required,min=2,max=50"`
	Slug      string    `gorm:"uniqueIndex;size:60" json:"slug"`
	Color     string    `gorm:"size:7;default:#6c757d" json:"color" validate:"hexcolor"`
	PostCount int       `gorm:"default:0" json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`
}

// API 响应结构
type APIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
	Timestamp  int64       `json:"timestamp"`
}

type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// 查询参数结构
type QueryParams struct {
	Page     int    `form:"page,default=1" validate:"min=1"`
	Limit    int    `form:"limit,default=10" validate:"min=1,max=100"`
	Sort     string `form:"sort,default=created_at"`
	Order    string `form:"order,default=desc" validate:"oneof=asc desc"`
	Search   string `form:"search"`
	Status   string `form:"status"`
	Category string `form:"category"`
	Tag      string `form:"tag"`
	Author   string `form:"author"`
}

// 全局变量
var (
	db       *gorm.DB
	validate *validator.Validate
)

// 初始化数据库
func initDatabase() error {
	var err error

	db, err = gorm.Open(sqlite.Open("advanced_blog.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 自动迁移
	err = db.AutoMigrate(&User{}, &Post{}, &Category{}, &Tag{})
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	// 创建示例数据
	createSampleData()

	fmt.Println("数据库初始化完成")
	return nil
}

// 创建示例数据
func createSampleData() {
	// 检查是否已有数据
	var count int64
	db.Model(&User{}).Count(&count)
	if count > 0 {
		return
	}

	// 创建分类
	categories := []Category{
		{Name: "Technology", Slug: "technology", Description: "Tech related posts", Color: "#007bff"},
		{Name: "Programming", Slug: "programming", Description: "Programming tutorials", Color: "#28a745"},
		{Name: "Web Development", Slug: "web-development", Description: "Web dev articles", Color: "#ffc107"},
	}
	db.Create(&categories)

	// 创建标签
	tags := []Tag{
		{Name: "Go", Slug: "go", Color: "#00ADD8"},
		{Name: "JavaScript", Slug: "javascript", Color: "#F7DF1E"},
		{Name: "API", Slug: "api", Color: "#FF6B6B"},
		{Name: "Database", Slug: "database", Color: "#336791"},
	}
	db.Create(&tags)

	// 创建用户
	users := []User{
		{Username: "alice", Email: "alice@example.com", Password: "password123", FirstName: "Alice", LastName: "Johnson", Age: 28, Role: "admin"},
		{Username: "bob", Email: "bob@example.com", Password: "password123", FirstName: "Bob", LastName: "Smith", Age: 32, Role: "user"},
	}
	db.Create(&users)

	// 创建文章
	posts := []Post{
		{Title: "Getting Started with Go", Content: "Go is a powerful language...", AuthorID: users[0].ID, CategoryID: categories[1].ID, Status: "published"},
		{Title: "Building APIs with Gin", Content: "Gin is a great framework...", AuthorID: users[0].ID, CategoryID: categories[2].ID, Status: "published"},
		{Title: "Database Design Principles", Content: "Good database design...", AuthorID: users[1].ID, CategoryID: categories[0].ID, Status: "draft"},
	}
	db.Create(&posts)

	// 为文章添加标签
	db.Model(&posts[0]).Association("Tags").Append(&tags[0], &tags[2])
	db.Model(&posts[1]).Association("Tags").Append(&tags[0], &tags[2])
	db.Model(&posts[2]).Association("Tags").Append(&tags[3])
}

// 中间件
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

func validationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("validator", validate)
		c.Next()
	}
}

// 响应辅助函数
func successResponse(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

func errorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success:   false,
		Message:   message,
		Error:     message,
		Timestamp: time.Now().Unix(),
	})
}

func paginatedResponse(c *gin.Context, data interface{}, pagination Pagination) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Success:    true,
		Data:       data,
		Pagination: pagination,
		Timestamp:  time.Now().Unix(),
	})
}

// 分页辅助函数
func paginate(page, limit int, total int64) Pagination {
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// 用户 API 处理器
func getUsersHandler(c *gin.Context) {
	var params QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		errorResponse(c, http.StatusBadRequest, "查询参数错误: "+err.Error())
		return
	}

	// 验证参数
	if err := validate.Struct(params); err != nil {
		errorResponse(c, http.StatusBadRequest, "参数验证失败: "+err.Error())
		return
	}

	// 构建查询
	query := db.Model(&User{})

	// 搜索
	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("username LIKE ? OR email LIKE ? OR first_name LIKE ? OR last_name LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}

	// 状态过滤
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页和排序
	offset := (params.Page - 1) * params.Limit
	orderClause := params.Sort + " " + params.Order

	var users []User
	query.Offset(offset).Limit(params.Limit).Order(orderClause).Find(&users)

	pagination := paginate(params.Page, params.Limit, total)
	paginatedResponse(c, users, pagination)
}

func getUserHandler(c *gin.Context) {
	id := c.Param("id")

	var user User
	if err := db.Preload("Posts").First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			errorResponse(c, http.StatusNotFound, "用户不存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "查询用户失败")
		return
	}

	successResponse(c, "获取用户成功", user)
}

func createUserHandler(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		errorResponse(c, http.StatusBadRequest, "JSON 解析失败: "+err.Error())
		return
	}

	// 验证数据
	if err := validate.Struct(user); err != nil {
		errorResponse(c, http.StatusBadRequest, "数据验证失败: "+err.Error())
		return
	}

	// 创建用户
	if err := db.Create(&user).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			errorResponse(c, http.StatusConflict, "用户名或邮箱已存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "创建用户失败")
		return
	}

	successResponse(c, "用户创建成功", user)
}

func updateUserHandler(c *gin.Context) {
	id := c.Param("id")

	var user User
	if err := db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			errorResponse(c, http.StatusNotFound, "用户不存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "查询用户失败")
		return
	}

	var updateData User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		errorResponse(c, http.StatusBadRequest, "JSON 解析失败: "+err.Error())
		return
	}

	// 验证数据
	if err := validate.Struct(updateData); err != nil {
		errorResponse(c, http.StatusBadRequest, "数据验证失败: "+err.Error())
		return
	}

	// 更新用户
	if err := db.Model(&user).Updates(updateData).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			errorResponse(c, http.StatusConflict, "用户名或邮箱已存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "更新用户失败")
		return
	}

	successResponse(c, "用户更新成功", user)
}

func deleteUserHandler(c *gin.Context) {
	id := c.Param("id")

	var user User
	if err := db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			errorResponse(c, http.StatusNotFound, "用户不存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "查询用户失败")
		return
	}

	// 软删除
	if err := db.Delete(&user).Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "删除用户失败")
		return
	}

	successResponse(c, "用户删除成功", nil)
}

// 文章 API 处理器
func getPostsHandler(c *gin.Context) {
	var params QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		errorResponse(c, http.StatusBadRequest, "查询参数错误: "+err.Error())
		return
	}

	// 构建查询
	query := db.Model(&Post{}).Preload("Author").Preload("Category").Preload("Tags")

	// 搜索
	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("title LIKE ? OR content LIKE ?", searchPattern, searchPattern)
	}

	// 状态过滤
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	// 分类过滤
	if params.Category != "" {
		query = query.Joins("JOIN categories ON categories.id = posts.category_id").
			Where("categories.slug = ?", params.Category)
	}

	// 标签过滤
	if params.Tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.slug = ?", params.Tag)
	}

	// 作者过滤
	if params.Author != "" {
		query = query.Joins("JOIN users ON users.id = posts.author_id").
			Where("users.username = ?", params.Author)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页和排序
	offset := (params.Page - 1) * params.Limit
	orderClause := params.Sort + " " + params.Order

	var posts []Post
	query.Offset(offset).Limit(params.Limit).Order(orderClause).Find(&posts)

	pagination := paginate(params.Page, params.Limit, total)
	paginatedResponse(c, posts, pagination)
}

func getPostHandler(c *gin.Context) {
	id := c.Param("id")

	var post Post
	if err := db.Preload("Author").Preload("Category").Preload("Tags").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			errorResponse(c, http.StatusNotFound, "文章不存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "查询文章失败")
		return
	}

	// 增加浏览量
	db.Model(&post).Update("view_count", gorm.Expr("view_count + ?", 1))

	successResponse(c, "获取文章成功", post)
}

func createPostHandler(c *gin.Context) {
	var post Post
	if err := c.ShouldBindJSON(&post); err != nil {
		errorResponse(c, http.StatusBadRequest, "JSON 解析失败: "+err.Error())
		return
	}

	// 验证数据
	if err := validate.Struct(post); err != nil {
		errorResponse(c, http.StatusBadRequest, "数据验证失败: "+err.Error())
		return
	}

	// 生成 slug
	post.Slug = generateSlug(post.Title)

	// 生成摘要
	if post.Excerpt == "" {
		post.Excerpt = generateExcerpt(post.Content, 200)
	}

	// 设置发布时间
	if post.Status == "published" && post.PublishedAt == nil {
		now := time.Now()
		post.PublishedAt = &now
	}

	// 创建文章
	if err := db.Create(&post).Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "创建文章失败")
		return
	}

	// 更新分类文章计数
	db.Model(&Category{}).Where("id = ?", post.CategoryID).Update("post_count", gorm.Expr("post_count + ?", 1))

	successResponse(c, "文章创建成功", post)
}

// 统计 API
func getStatsHandler(c *gin.Context) {
	stats := make(map[string]interface{})

	// 用户统计
	var userCount int64
	db.Model(&User{}).Count(&userCount)
	stats["total_users"] = userCount

	var activeUserCount int64
	db.Model(&User{}).Where("status = ?", "active").Count(&activeUserCount)
	stats["active_users"] = activeUserCount

	// 文章统计
	var postCount int64
	db.Model(&Post{}).Count(&postCount)
	stats["total_posts"] = postCount

	var publishedPostCount int64
	db.Model(&Post{}).Where("status = ?", "published").Count(&publishedPostCount)
	stats["published_posts"] = publishedPostCount

	// 分类统计
	var categoryCount int64
	db.Model(&Category{}).Count(&categoryCount)
	stats["total_categories"] = categoryCount

	// 标签统计
	var tagCount int64
	db.Model(&Tag{}).Count(&tagCount)
	stats["total_tags"] = tagCount

	// 热门文章
	var popularPosts []Post
	db.Preload("Author").Limit(5).Order("view_count DESC").Find(&popularPosts)
	stats["popular_posts"] = popularPosts

	// 最新文章
	var recentPosts []Post
	db.Preload("Author").Where("status = ?", "published").Limit(5).Order("created_at DESC").Find(&recentPosts)
	stats["recent_posts"] = recentPosts

	successResponse(c, "获取统计信息成功", stats)
}

// 辅助函数
func generateSlug(title string) string {
	// 简单的 slug 生成（实际项目中应该使用更完善的实现）
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// 移除特殊字符等...
	return slug
}

func generateExcerpt(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}
	return content[:maxLength] + "..."
}

func main() {
	fmt.Println("=== 高级 API 开发学习 ===")

	// 初始化验证器
	validate = validator.New()

	// 初始化数据库
	if err := initDatabase(); err != nil {
		log.Fatal(err)
	}

	// 获取数据库连接
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 创建 Gin 实例
	r := gin.Default()

	// 添加中间件
	r.Use(corsMiddleware())
	r.Use(validationMiddleware())

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 用户路由
		users := api.Group("/users")
		{
			users.GET("", getUsersHandler)
			users.POST("", createUserHandler)
			users.GET("/:id", getUserHandler)
			users.PUT("/:id", updateUserHandler)
			users.DELETE("/:id", deleteUserHandler)
		}

		// 文章路由
		posts := api.Group("/posts")
		{
			posts.GET("", getPostsHandler)
			posts.POST("", createPostHandler)
			posts.GET("/:id", getPostHandler)
		}

		// 统计路由
		api.GET("/stats", getStatsHandler)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		successResponse(c, "服务健康", map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
		})
	})

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println()
	fmt.Println("API 端点:")
	fmt.Println("  GET    /api/v1/users          - 获取用户列表")
	fmt.Println("  POST   /api/v1/users          - 创建用户")
	fmt.Println("  GET    /api/v1/users/:id      - 获取用户详情")
	fmt.Println("  PUT    /api/v1/users/:id      - 更新用户")
	fmt.Println("  DELETE /api/v1/users/:id      - 删除用户")
	fmt.Println("  GET    /api/v1/posts          - 获取文章列表")
	fmt.Println("  POST   /api/v1/posts          - 创建文章")
	fmt.Println("  GET    /api/v1/posts/:id      - 获取文章详情")
	fmt.Println("  GET    /api/v1/stats          - 获取统计信息")
	fmt.Println("  GET    /health                - 健康检查")
	fmt.Println()
	fmt.Println("查询参数示例:")
	fmt.Println("  ?page=1&limit=10&sort=created_at&order=desc")
	fmt.Println("  ?search=keyword&status=active&category=tech")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
