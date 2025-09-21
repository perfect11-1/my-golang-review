package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 用户模型
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Email     string         `gorm:"uniqueIndex;size:100;not null" json:"email"`
	Age       int            `gorm:"check:age > 0" json:"age"`
	Active    bool           `gorm:"default:true" json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 软删除

	// 关联关系
	Profile *Profile `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"profile,omitempty"`
	Posts   []Post   `gorm:"foreignKey:AuthorID" json:"posts,omitempty"`
}

// 用户资料模型
type Profile struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"uniqueIndex" json:"user_id"`
	Bio      string `gorm:"type:text" json:"bio"`
	Avatar   string `gorm:"size:255" json:"avatar"`
	Website  string `gorm:"size:255" json:"website"`
	Location string `gorm:"size:100" json:"location"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 文章模型
type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"size:200;not null" json:"title"`
	Content   string         `gorm:"type:text" json:"content"`
	AuthorID  uint           `gorm:"not null;index" json:"author_id"`
	Published bool           `gorm:"default:false" json:"published"`
	ViewCount int            `gorm:"default:0" json:"view_count"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联关系
	Author   User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Tags     []Tag     `gorm:"many2many:post_tags;" json:"tags,omitempty"`
	Comments []Comment `gorm:"foreignKey:PostID" json:"comments,omitempty"`
}

// 标签模型
type Tag struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Color string `gorm:"size:7;default:#007bff" json:"color"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 多对多关系
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`
}

// 评论模型
type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	AuthorID  uint           `gorm:"not null;index" json:"author_id"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	ParentID  *uint          `gorm:"index" json:"parent_id"` // 支持回复评论
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联关系
	Post    Post      `gorm:"foreignKey:PostID" json:"post,omitempty"`
	Author  User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Parent  *Comment  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Replies []Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

var db *gorm.DB

// 初始化数据库
func initGormDatabase() error {
	var err error

	// 连接数据库
	db, err = gorm.Open(sqlite.Open("gorm_blog.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 显示 SQL 日志
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 获取底层 sql.DB 对象进行连接池配置
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %v", err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	fmt.Println("GORM 数据库连接成功")
	return nil
}

// 自动迁移数据库
func migrateDatabase() error {
	err := db.AutoMigrate(&User{}, &Profile{}, &Post{}, &Tag{}, &Comment{})
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	fmt.Println("数据库迁移完成")
	return nil
}

// 创建种子数据
func seedData() error {
	// 检查是否已有数据
	var userCount int64
	db.Model(&User{}).Count(&userCount)
	if userCount > 0 {
		fmt.Println("数据已存在，跳过种子数据创建")
		return nil
	}

	// 创建用户
	users := []User{
		{
			Name:  "Alice Johnson",
			Email: "alice@example.com",
			Age:   28,
			Profile: &Profile{
				Bio:      "Full-stack developer passionate about Go and React",
				Avatar:   "https://example.com/avatars/alice.jpg",
				Website:  "https://alice.dev",
				Location: "San Francisco, CA",
			},
		},
		{
			Name:  "Bob Smith",
			Email: "bob@example.com",
			Age:   32,
			Profile: &Profile{
				Bio:      "DevOps engineer and cloud architecture enthusiast",
				Avatar:   "https://example.com/avatars/bob.jpg",
				Website:  "https://bobsmith.tech",
				Location: "New York, NY",
			},
		},
		{
			Name:  "Charlie Brown",
			Email: "charlie@example.com",
			Age:   25,
			Profile: &Profile{
				Bio:      "Frontend developer specializing in modern JavaScript frameworks",
				Avatar:   "https://example.com/avatars/charlie.jpg",
				Location: "Austin, TX",
			},
		},
	}

	// 批量创建用户（包括关联的 Profile）
	if err := db.Create(&users).Error; err != nil {
		return fmt.Errorf("创建用户失败: %v", err)
	}

	// 创建标签
	tags := []Tag{
		{Name: "Go", Color: "#00ADD8"},
		{Name: "JavaScript", Color: "#F7DF1E"},
		{Name: "React", Color: "#61DAFB"},
		{Name: "DevOps", Color: "#326CE5"},
		{Name: "Database", Color: "#336791"},
		{Name: "API", Color: "#FF6B6B"},
	}

	if err := db.Create(&tags).Error; err != nil {
		return fmt.Errorf("创建标签失败: %v", err)
	}

	// 创建文章
	posts := []Post{
		{
			Title:     "Getting Started with Go",
			Content:   "Go is a powerful programming language developed by Google. In this post, we'll explore the basics of Go programming...",
			AuthorID:  users[0].ID,
			Published: true,
			ViewCount: 150,
		},
		{
			Title:     "Building RESTful APIs with Gin",
			Content:   "Gin is a popular web framework for Go. Let's learn how to build robust APIs using Gin framework...",
			AuthorID:  users[0].ID,
			Published: true,
			ViewCount: 89,
		},
		{
			Title:     "Docker and Kubernetes Best Practices",
			Content:   "Container orchestration is crucial for modern applications. Here are some best practices for Docker and Kubernetes...",
			AuthorID:  users[1].ID,
			Published: true,
			ViewCount: 234,
		},
		{
			Title:     "Modern JavaScript Development",
			Content:   "JavaScript has evolved significantly. Let's explore modern JavaScript features and development practices...",
			AuthorID:  users[2].ID,
			Published: false,
			ViewCount: 45,
		},
	}

	if err := db.Create(&posts).Error; err != nil {
		return fmt.Errorf("创建文章失败: %v", err)
	}

	// 为文章添加标签（多对多关系）
	// 第一篇文章添加 Go 和 API 标签
	if err := db.Model(&posts[0]).Association("Tags").Append(&tags[0], &tags[5]); err != nil {
		return fmt.Errorf("添加文章标签失败: %v", err)
	}

	// 第二篇文章添加 Go 和 API 标签
	if err := db.Model(&posts[1]).Association("Tags").Append(&tags[0], &tags[5]); err != nil {
		return fmt.Errorf("添加文章标签失败: %v", err)
	}

	// 第三篇文章添加 DevOps 标签
	if err := db.Model(&posts[2]).Association("Tags").Append(&tags[3]); err != nil {
		return fmt.Errorf("添加文章标签失败: %v", err)
	}

	// 第四篇文章添加 JavaScript 和 React 标签
	if err := db.Model(&posts[3]).Association("Tags").Append(&tags[1], &tags[2]); err != nil {
		return fmt.Errorf("添加文章标签失败: %v", err)
	}

	// 创建评论
	comments := []Comment{
		{
			PostID:   posts[0].ID,
			AuthorID: users[1].ID,
			Content:  "Great introduction to Go! Very helpful for beginners.",
		},
		{
			PostID:   posts[0].ID,
			AuthorID: users[2].ID,
			Content:  "Thanks for sharing. Looking forward to more Go content.",
		},
		{
			PostID:   posts[1].ID,
			AuthorID: users[2].ID,
			Content:  "Gin is indeed a fantastic framework. The examples are very clear.",
		},
	}

	if err := db.Create(&comments).Error; err != nil {
		return fmt.Errorf("创建评论失败: %v", err)
	}

	// 创建回复评论
	reply := Comment{
		PostID:   posts[0].ID,
		AuthorID: users[0].ID,
		Content:  "Thank you for the feedback! More Go tutorials coming soon.",
		ParentID: &comments[0].ID,
	}

	if err := db.Create(&reply).Error; err != nil {
		return fmt.Errorf("创建回复失败: %v", err)
	}

	fmt.Println("种子数据创建完成")
	return nil
}

// GORM 查询演示
func demonstrateQueries() {
	fmt.Println("\n=== GORM 查询演示 ===")

	// 1. 基本查询
	fmt.Println("\n1. 基本查询:")
	var users []User
	db.Find(&users)
	fmt.Printf("所有用户数量: %d\n", len(users))

	// 2. 条件查询
	fmt.Println("\n2. 条件查询:")
	var activeUsers []User
	db.Where("active = ?", true).Find(&activeUsers)
	fmt.Printf("活跃用户数量: %d\n", len(activeUsers))

	// 3. 预加载关联数据
	fmt.Println("\n3. 预加载关联数据:")
	var usersWithProfile []User
	db.Preload("Profile").Find(&usersWithProfile)
	for _, user := range usersWithProfile {
		fmt.Printf("用户: %s", user.Name)
		if user.Profile != nil {
			fmt.Printf(" - 简介: %s", user.Profile.Bio)
		}
		fmt.Println()
	}

	// 4. 复杂查询 - 查找有文章的用户
	fmt.Println("\n4. 查找有文章的用户:")
	var authorsWithPosts []User
	db.Preload("Posts").Joins("JOIN posts ON posts.author_id = users.id").
		Group("users.id").Find(&authorsWithPosts)

	for _, author := range authorsWithPosts {
		fmt.Printf("作者: %s, 文章数: %d\n", author.Name, len(author.Posts))
	}

	// 5. 聚合查询
	fmt.Println("\n5. 聚合查询:")
	var totalPosts int64
	db.Model(&Post{}).Count(&totalPosts)
	fmt.Printf("总文章数: %d\n", totalPosts)

	var avgViewCount float64
	db.Model(&Post{}).Select("AVG(view_count)").Row().Scan(&avgViewCount)
	fmt.Printf("平均浏览量: %.2f\n", avgViewCount)

	// 6. 分页查询
	fmt.Println("\n6. 分页查询 (第1页，每页2条):")
	var paginatedPosts []Post
	db.Preload("Author").Preload("Tags").
		Limit(2).Offset(0).Order("created_at desc").Find(&paginatedPosts)

	for _, post := range paginatedPosts {
		fmt.Printf("文章: %s, 作者: %s, 标签数: %d\n",
			post.Title, post.Author.Name, len(post.Tags))
	}

	// 7. 复杂关联查询
	fmt.Println("\n7. 查找包含特定标签的文章:")
	var goArticles []Post
	db.Preload("Author").Preload("Tags").
		Joins("JOIN post_tags ON post_tags.post_id = posts.id").
		Joins("JOIN tags ON tags.id = post_tags.tag_id").
		Where("tags.name = ?", "Go").Find(&goArticles)

	for _, post := range goArticles {
		fmt.Printf("Go 文章: %s, 作者: %s\n", post.Title, post.Author.Name)
	}

	// 8. 子查询
	fmt.Println("\n8. 子查询 - 查找评论最多的文章:")
	var mostCommentedPost Post
	db.Preload("Author").Preload("Comments").
		Select("posts.*, COUNT(comments.id) as comment_count").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id").Order("comment_count DESC").First(&mostCommentedPost)

	fmt.Printf("评论最多的文章: %s, 评论数: %d\n",
		mostCommentedPost.Title, len(mostCommentedPost.Comments))
}

// GORM 更新和删除演示
func demonstrateUpdatesAndDeletes() {
	fmt.Println("\n=== GORM 更新和删除演示 ===")

	// 1. 更新单个字段
	fmt.Println("\n1. 更新单个字段:")
	result := db.Model(&User{}).Where("email = ?", "alice@example.com").Update("age", 29)
	fmt.Printf("更新了 %d 条记录\n", result.RowsAffected)

	// 2. 更新多个字段
	fmt.Println("\n2. 更新多个字段:")
	db.Model(&User{}).Where("email = ?", "bob@example.com").Updates(User{
		Name: "Robert Smith",
		Age:  33,
	})

	// 3. 使用 Select 指定要更新的字段
	fmt.Println("\n3. 选择性更新:")
	db.Model(&User{}).Where("email = ?", "charlie@example.com").
		Select("name", "age").Updates(User{
		Name: "Charles Brown",
		Age:  26,
	})

	// 4. 批量更新
	fmt.Println("\n4. 批量更新:")
	db.Model(&Post{}).Where("published = ?", false).Update("published", true)

	// 5. 软删除
	fmt.Println("\n5. 软删除演示:")
	// 创建一个测试用户
	testUser := User{
		Name:  "Test User",
		Email: "test@example.com",
		Age:   20,
	}
	db.Create(&testUser)

	// 软删除
	db.Delete(&testUser)
	fmt.Printf("软删除用户: %s\n", testUser.Name)

	// 查询时会自动排除软删除的记录
	var normalUsers []User
	db.Find(&normalUsers)
	fmt.Printf("正常用户数量: %d\n", len(normalUsers))

	// 查询包括软删除的记录
	var allUsers []User
	db.Unscoped().Find(&allUsers)
	fmt.Printf("包括软删除的用户数量: %d\n", len(allUsers))

	// 恢复软删除的记录
	db.Unscoped().Model(&testUser).Update("deleted_at", nil)
	fmt.Println("恢复软删除的用户")

	// 永久删除
	db.Unscoped().Delete(&testUser)
	fmt.Println("永久删除测试用户")
}

// 事务演示
func demonstrateTransactions() {
	fmt.Println("\n=== GORM 事务演示 ===")

	// 1. 手动事务
	fmt.Println("\n1. 手动事务:")
	tx := db.Begin()

	// 创建用户
	newUser := User{
		Name:  "Transaction User",
		Email: "tx@example.com",
		Age:   25,
	}

	if err := tx.Create(&newUser).Error; err != nil {
		tx.Rollback()
		fmt.Printf("创建用户失败: %v\n", err)
		return
	}

	// 创建用户资料
	profile := Profile{
		UserID: newUser.ID,
		Bio:    "Created in transaction",
	}

	if err := tx.Create(&profile).Error; err != nil {
		tx.Rollback()
		fmt.Printf("创建资料失败: %v\n", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		fmt.Printf("提交事务失败: %v\n", err)
		return
	}

	fmt.Println("事务提交成功")

	// 2. 自动事务
	fmt.Println("\n2. 自动事务:")
	err := db.Transaction(func(tx *gorm.DB) error {
		// 在事务中执行操作
		post := Post{
			Title:    "Transaction Post",
			Content:  "This post was created in a transaction",
			AuthorID: newUser.ID,
		}

		if err := tx.Create(&post).Error; err != nil {
			return err
		}

		// 更新用户的文章计数（假设有这个字段）
		if err := tx.Model(&newUser).Update("updated_at", time.Now()).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		fmt.Printf("事务执行失败: %v\n", err)
	} else {
		fmt.Println("自动事务执行成功")
	}
}

// 高级查询演示
func demonstrateAdvancedQueries() {
	fmt.Println("\n=== GORM 高级查询演示 ===")

	// 1. 原生 SQL
	fmt.Println("\n1. 原生 SQL 查询:")
	var results []struct {
		UserName   string
		PostCount  int
		TotalViews int
	}

	db.Raw(`
		SELECT u.name as user_name, 
		       COUNT(p.id) as post_count,
		       COALESCE(SUM(p.view_count), 0) as total_views
		FROM users u
		LEFT JOIN posts p ON p.author_id = u.id AND p.deleted_at IS NULL
		WHERE u.deleted_at IS NULL
		GROUP BY u.id, u.name
		ORDER BY post_count DESC
	`).Scan(&results)

	for _, result := range results {
		fmt.Printf("用户: %s, 文章数: %d, 总浏览量: %d\n",
			result.UserName, result.PostCount, result.TotalViews)
	}

	// 2. 动态查询构建
	fmt.Println("\n2. 动态查询构建:")
	query := db.Model(&Post{}).Preload("Author").Preload("Tags")

	// 根据条件动态添加查询条件
	published := true
	if published {
		query = query.Where("published = ?", true)
	}

	minViews := 50
	if minViews > 0 {
		query = query.Where("view_count >= ?", minViews)
	}

	var filteredPosts []Post
	query.Find(&filteredPosts)

	fmt.Printf("符合条件的文章数: %d\n", len(filteredPosts))
	for _, post := range filteredPosts {
		fmt.Printf("- %s (浏览量: %d)\n", post.Title, post.ViewCount)
	}

	// 3. 复杂的关联查询
	fmt.Println("\n3. 查找有评论的文章及其评论:")
	var postsWithComments []Post
	db.Preload("Comments", func(db *gorm.DB) *gorm.DB {
		return db.Preload("Author").Order("created_at ASC")
	}).Preload("Author").Where("id IN (?)",
		db.Model(&Comment{}).Select("DISTINCT post_id")).Find(&postsWithComments)

	for _, post := range postsWithComments {
		fmt.Printf("文章: %s (评论数: %d)\n", post.Title, len(post.Comments))
		for _, comment := range post.Comments {
			fmt.Printf("  - %s: %s\n", comment.Author.Name, comment.Content)
		}
	}
}

func main() {
	fmt.Println("=== GORM ORM 框架学习 ===")

	// 初始化数据库
	if err := initGormDatabase(); err != nil {
		log.Fatal(err)
	}

	// 获取底层数据库连接以便在程序结束时关闭
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 自动迁移
	if err := migrateDatabase(); err != nil {
		log.Fatal(err)
	}

	// 创建种子数据
	if err := seedData(); err != nil {
		log.Fatal(err)
	}

	// 演示各种查询
	demonstrateQueries()

	// 演示更新和删除
	demonstrateUpdatesAndDeletes()

	// 演示事务
	demonstrateTransactions()

	// 演示高级查询
	demonstrateAdvancedQueries()

	fmt.Println("\n=== GORM 学习要点总结 ===")
	fmt.Println("1. 模型定义和关联关系")
	fmt.Println("2. 自动迁移和种子数据")
	fmt.Println("3. 基本 CRUD 操作")
	fmt.Println("4. 预加载和关联查询")
	fmt.Println("5. 聚合查询和分页")
	fmt.Println("6. 软删除和硬删除")
	fmt.Println("7. 事务处理")
	fmt.Println("8. 原生 SQL 和动态查询")
	fmt.Println("9. 性能优化技巧")

	fmt.Println("\n数据库文件保存在: ./gorm_blog.db")
}
