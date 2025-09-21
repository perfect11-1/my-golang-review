// 博客系统主程序
package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"my-golang-review/06-full-web-app/config"
	"my-golang-review/06-full-web-app/middleware"
	"my-golang-review/06-full-web-app/models"
	"my-golang-review/06-full-web-app/utils"
)

var db *gorm.DB

// 初始化数据库
func initDatabase() error {
	var err error

	// 加载配置
	if err := config.LoadConfig(); err != nil {
		return fmt.Errorf("加载配置失败: %v", err)
	}

	// 连接数据库
	dsn := config.AppConfig.GetDSN()
	db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 自动迁移
	err = db.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Category{},
		&models.Tag{},
		&models.Comment{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	// 创建示例数据
	if err := createSampleData(); err != nil {
		return fmt.Errorf("创建示例数据失败: %v", err)
	}

	fmt.Println("数据库初始化完成")
	return nil
}

// 创建示例数据
func createSampleData() error {
	// 检查是否已有数据
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		return nil
	}

	// 创建管理员用户
	adminPassword, _ := utils.HashPassword("admin123")
	admin := models.User{
		Username: "admin",
		Email:    "admin@example.com",
		Password: adminPassword,
		Nickname: "管理员",
		Role:     "admin",
		Status:   "active",
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	// 创建普通用户
	userPassword, _ := utils.HashPassword("user123")
	user := models.User{
		Username: "user",
		Email:    "user@example.com",
		Password: userPassword,
		Nickname: "普通用户",
		Role:     "user",
		Status:   "active",
	}
	if err := db.Create(&user).Error; err != nil {
		return err
	}

	// 创建分类
	categories := []models.Category{
		{Name: "技术", Slug: "tech", Description: "技术相关文章", Color: "#007bff"},
		{Name: "生活", Slug: "life", Description: "生活感悟", Color: "#28a745"},
		{Name: "学习", Slug: "study", Description: "学习笔记", Color: "#ffc107"},
	}
	if err := db.Create(&categories).Error; err != nil {
		return err
	}

	// 创建标签
	tags := []models.Tag{
		{Name: "Go", Slug: "go", Color: "#00ADD8"},
		{Name: "Web开发", Slug: "web-dev", Color: "#61DAFB"},
		{Name: "数据库", Slug: "database", Color: "#336791"},
	}
	if err := db.Create(&tags).Error; err != nil {
		return err
	}

	// 创建文章
	posts := []models.Post{
		{
			Title:      "Go语言入门指南",
			Content:    "这是一篇关于Go语言入门的详细指南...",
			Excerpt:    "Go语言是Google开发的编程语言，具有简洁、高效的特点。",
			AuthorID:   admin.ID,
			CategoryID: categories[0].ID,
			Status:     "published",
			Featured:   true,
		},
		{
			Title:      "Web开发最佳实践",
			Content:    "在Web开发中，有许多最佳实践需要遵循...",
			Excerpt:    "本文总结了Web开发中的一些最佳实践和经验。",
			AuthorID:   admin.ID,
			CategoryID: categories[0].ID,
			Status:     "published",
		},
		{
			Title:      "学习笔记：数据库设计",
			Content:    "数据库设计是软件开发中的重要环节...",
			Excerpt:    "良好的数据库设计是系统性能和可维护性的基础。",
			AuthorID:   user.ID,
			CategoryID: categories[2].ID,
			Status:     "draft",
		},
	}
	if err := db.Create(&posts).Error; err != nil {
		return err
	}

	// 为文章添加标签
	db.Model(&posts[0]).Association("Tags").Append(&tags[0])
	db.Model(&posts[1]).Association("Tags").Append(&tags[1])
	db.Model(&posts[2]).Association("Tags").Append(&tags[2])

	// 创建评论
	comments := []models.Comment{
		{
			PostID:  posts[0].ID,
			UserID:  user.ID,
			Content: "这篇文章写得很好，对初学者很有帮助！",
			Status:  "approved",
		},
		{
			PostID:  posts[1].ID,
			UserID:  user.ID,
			Content: "感谢分享这些实用的经验。",
			Status:  "approved",
		},
	}
	if err := db.Create(&comments).Error; err != nil {
		return err
	}

	fmt.Println("示例数据创建完成")
	return nil
}

// 设置路由
func setupRoutes() *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(config.AppConfig.Server.Mode)

	r := gin.New()

	// 添加中间件
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.ErrorLoggerMiddleware())
	r.Use(gin.Recovery())

	// 静态文件服务
	r.Static("/static", "./06-full-web-app/static")
	r.Static("/uploads", "./06-full-web-app/uploads")

	// 模板文件
	r.LoadHTMLGlob("06-full-web-app/templates/*")

	// 首页
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "博客系统",
		})
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		utils.SuccessResponse(c, "系统运行正常", gin.H{
			"status":    "healthy",
			"timestamp": "2024-01-01 00:00:00",
		})
	})

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 认证相关路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", registerHandler)
			auth.POST("/login", loginHandler)
			auth.POST("/logout", middleware.AuthMiddleware(), logoutHandler)
			auth.GET("/profile", middleware.AuthMiddleware(), profileHandler)
		}

		// 文章相关路由
		posts := api.Group("/posts")
		{
			posts.GET("", getPostsHandler)
			posts.GET("/:id", getPostHandler)
			posts.POST("", middleware.AuthMiddleware(), createPostHandler)
			posts.PUT("/:id", middleware.AuthMiddleware(), updatePostHandler)
			posts.DELETE("/:id", middleware.AuthMiddleware(), deletePostHandler)
		}

		// 评论相关路由
		comments := api.Group("/comments")
		{
			comments.GET("/post/:id", getCommentsHandler)
			comments.POST("", middleware.AuthMiddleware(), createCommentHandler)
			comments.DELETE("/:id", middleware.AuthMiddleware(), deleteCommentHandler)
		}

		// 管理员路由
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
		{
			admin.GET("/stats", getStatsHandler)
			admin.GET("/users", getUsersHandler)
			admin.PUT("/users/:id", updateUserStatusHandler)
		}
	}

	return r
}

// 简化的处理器函数（实际项目中应该分离到不同文件）
func registerHandler(c *gin.Context) {
	utils.SuccessResponse(c, "注册功能待实现", nil)
}

func loginHandler(c *gin.Context) {
	utils.SuccessResponse(c, "登录功能待实现", nil)
}

func logoutHandler(c *gin.Context) {
	utils.SuccessResponse(c, "登出成功", nil)
}

func profileHandler(c *gin.Context) {
	utils.SuccessResponse(c, "获取用户信息成功", nil)
}

func getPostsHandler(c *gin.Context) {
	var posts []models.Post
	db.Preload("Author").Preload("Category").Where("status = ?", "published").Find(&posts)

	var response []models.PostListResponse
	for _, post := range posts {
		response = append(response, post.ToListResponse())
	}

	utils.SuccessResponse(c, "获取文章列表成功", response)
}

func getPostHandler(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := db.Preload("Author").Preload("Category").Preload("Tags").Preload("Comments.User").First(&post, id).Error; err != nil {
		utils.NotFoundResponse(c, "文章不存在")
		return
	}

	// 增加浏览量
	db.Model(&post).Update("view_count", post.ViewCount+1)

	utils.SuccessResponse(c, "获取文章详情成功", post.ToDetailResponse())
}

func createPostHandler(c *gin.Context) {
	utils.SuccessResponse(c, "创建文章功能待实现", nil)
}

func updatePostHandler(c *gin.Context) {
	utils.SuccessResponse(c, "更新文章功能待实现", nil)
}

func deletePostHandler(c *gin.Context) {
	utils.SuccessResponse(c, "删除文章功能待实现", nil)
}

func getCommentsHandler(c *gin.Context) {
	postID := c.Param("id")
	var comments []models.Comment

	db.Preload("User").Where("post_id = ? AND status = ?", postID, "approved").Find(&comments)

	var response []models.CommentResponse
	for _, comment := range comments {
		response = append(response, comment.ToResponse())
	}

	utils.SuccessResponse(c, "获取评论列表成功", response)
}

func createCommentHandler(c *gin.Context) {
	utils.SuccessResponse(c, "创建评论功能待实现", nil)
}

func deleteCommentHandler(c *gin.Context) {
	utils.SuccessResponse(c, "删除评论功能待实现", nil)
}

func getStatsHandler(c *gin.Context) {
	stats := gin.H{
		"total_users":    0,
		"total_posts":    0,
		"total_comments": 0,
	}

	db.Model(&models.User{}).Count(&stats["total_users"].(int64))
	db.Model(&models.Post{}).Count(&stats["total_posts"].(int64))
	db.Model(&models.Comment{}).Count(&stats["total_comments"].(int64))

	utils.SuccessResponse(c, "获取统计信息成功", stats)
}

func getUsersHandler(c *gin.Context) {
	utils.SuccessResponse(c, "获取用户列表功能待实现", nil)
}

func updateUserStatusHandler(c *gin.Context) {
	utils.SuccessResponse(c, "更新用户状态功能待实现", nil)
}

func main() {
	fmt.Println("=== 博客系统启动 ===")

	// 初始化 JWT
	utils.InitJWT("your-secret-key-change-in-production")

	// 初始化数据库
	if err := initDatabase(); err != nil {
		log.Fatal("数据库初始化失败:", err)
	}

	// 获取数据库连接
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 设置路由
	r := setupRoutes()

	// 启动服务器
	addr := config.AppConfig.GetServerAddr()
	fmt.Printf("服务器启动在 http://%s\n", addr)
	fmt.Println()
	fmt.Println("API 端点:")
	fmt.Println("  GET    /                     - 首页")
	fmt.Println("  GET    /health               - 健康检查")
	fmt.Println("  POST   /api/v1/auth/register - 用户注册")
	fmt.Println("  POST   /api/v1/auth/login    - 用户登录")
	fmt.Println("  GET    /api/v1/posts         - 获取文章列表")
	fmt.Println("  GET    /api/v1/posts/:id     - 获取文章详情")
	fmt.Println("  GET    /api/v1/admin/stats   - 获取统计信息")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	if err := r.Run(addr); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
