package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 博客文章结构体
type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Published bool      `json:"published"`
}

// 评论结构体
type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// API 响应结构体
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// 分页响应结构体
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// 内存数据存储
var (
	posts         = []Post{}
	comments      = []Comment{}
	nextPostID    = 1
	nextCommentID = 1
)

// 初始化示例数据
func initData() {
	posts = []Post{
		{
			ID:        1,
			Title:     "Go 语言入门指南",
			Content:   "Go 是 Google 开发的一门现代编程语言，具有简洁的语法和强大的并发能力...",
			Author:    "Alice",
			Tags:      []string{"golang", "编程", "入门"},
			CreatedAt: time.Now().AddDate(0, 0, -5),
			UpdatedAt: time.Now().AddDate(0, 0, -5),
			Published: true,
		},
		{
			ID:        2,
			Title:     "Web 开发最佳实践",
			Content:   "在进行 Web 开发时，我们需要考虑安全性、性能和可维护性...",
			Author:    "Bob",
			Tags:      []string{"web", "开发", "最佳实践"},
			CreatedAt: time.Now().AddDate(0, 0, -3),
			UpdatedAt: time.Now().AddDate(0, 0, -2),
			Published: true,
		},
		{
			ID:        3,
			Title:     "数据库设计原则",
			Content:   "良好的数据库设计是应用程序成功的关键...",
			Author:    "Charlie",
			Tags:      []string{"数据库", "设计", "原则"},
			CreatedAt: time.Now().AddDate(0, 0, -1),
			UpdatedAt: time.Now().AddDate(0, 0, -1),
			Published: false,
		},
	}

	comments = []Comment{
		{
			ID:        1,
			PostID:    1,
			Author:    "David",
			Content:   "很好的入门文章，对新手很有帮助！",
			CreatedAt: time.Now().AddDate(0, 0, -4),
		},
		{
			ID:        2,
			PostID:    1,
			Author:    "Eve",
			Content:   "期待更多关于 Go 并发的内容。",
			CreatedAt: time.Now().AddDate(0, 0, -3),
		},
		{
			ID:        3,
			PostID:    2,
			Author:    "Frank",
			Content:   "实用的建议，已经在项目中应用了。",
			CreatedAt: time.Now().AddDate(0, 0, -2),
		},
	}

	nextPostID = 4
	nextCommentID = 4
}

// 发送 JSON 响应
func sendJSONResponse(w http.ResponseWriter, statusCode int, response interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// 发送成功响应
func sendSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	response := APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
	sendJSONResponse(w, http.StatusOK, response)
}

// 发送错误响应
func sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := APIResponse{
		Success: false,
		Message: message,
		Error:   message,
	}
	sendJSONResponse(w, statusCode, response)
}

// 发送分页响应
func sendPaginatedResponse(w http.ResponseWriter, data interface{}, page, limit, total int) {
	totalPages := (total + limit - 1) / limit

	response := PaginatedResponse{
		Success: true,
		Data:    data,
		Pagination: Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
	sendJSONResponse(w, http.StatusOK, response)
}

// CORS 中间件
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

// 日志中间件
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		duration := time.Since(start)
		log.Printf("%s %s %s %v", r.Method, r.URL.Path, r.RemoteAddr, duration)
	}
}

// API 根路径
func apiRootHandler(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"name":        "博客 API",
		"version":     "1.0.0",
		"description": "一个简单的博客 RESTful API",
		"endpoints": map[string]interface{}{
			"posts": map[string]string{
				"GET /api/posts":        "获取文章列表",
				"POST /api/posts":       "创建新文章",
				"GET /api/posts/:id":    "获取指定文章",
				"PUT /api/posts/:id":    "更新文章",
				"DELETE /api/posts/:id": "删除文章",
			},
			"comments": map[string]string{
				"GET /api/posts/:id/comments":  "获取文章评论",
				"POST /api/posts/:id/comments": "添加评论",
				"DELETE /api/comments/:id":     "删除评论",
			},
		},
		"timestamp": time.Now().Unix(),
	}

	sendSuccessResponse(w, "API 信息", info)
}

// 获取文章列表
func getPostsHandler(w http.ResponseWriter, r *http.Request) {
	// 解析查询参数
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	author := r.URL.Query().Get("author")
	tag := r.URL.Query().Get("tag")
	published := r.URL.Query().Get("published")
	search := r.URL.Query().Get("search")

	// 过滤文章
	var filteredPosts []Post
	for _, post := range posts {
		// 作者过滤
		if author != "" && !strings.EqualFold(post.Author, author) {
			continue
		}

		// 标签过滤
		if tag != "" {
			hasTag := false
			for _, t := range post.Tags {
				if strings.EqualFold(t, tag) {
					hasTag = true
					break
				}
			}
			if !hasTag {
				continue
			}
		}

		// 发布状态过滤
		if published != "" {
			isPublished, _ := strconv.ParseBool(published)
			if post.Published != isPublished {
				continue
			}
		}

		// 搜索过滤
		if search != "" {
			searchLower := strings.ToLower(search)
			if !strings.Contains(strings.ToLower(post.Title), searchLower) &&
				!strings.Contains(strings.ToLower(post.Content), searchLower) {
				continue
			}
		}

		filteredPosts = append(filteredPosts, post)
	}

	// 分页
	total := len(filteredPosts)
	start := (page - 1) * limit
	end := start + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	result := filteredPosts[start:end]
	sendPaginatedResponse(w, result, page, limit, total)
}

// 获取指定文章
func getPostHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	if strings.Contains(idStr, "/") {
		// 处理评论相关的路径
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的文章 ID")
		return
	}

	for _, post := range posts {
		if post.ID == id {
			sendSuccessResponse(w, "获取文章成功", post)
			return
		}
	}

	sendErrorResponse(w, http.StatusNotFound, "文章不存在")
}

// 创建文章
func createPostHandler(w http.ResponseWriter, r *http.Request) {
	var newPost Post

	if err := json.NewDecoder(r.Body).Decode(&newPost); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "JSON 解析失败")
		return
	}

	// 验证必填字段
	if newPost.Title == "" {
		sendErrorResponse(w, http.StatusBadRequest, "标题不能为空")
		return
	}

	if newPost.Content == "" {
		sendErrorResponse(w, http.StatusBadRequest, "内容不能为空")
		return
	}

	if newPost.Author == "" {
		sendErrorResponse(w, http.StatusBadRequest, "作者不能为空")
		return
	}

	// 设置文章属性
	newPost.ID = nextPostID
	nextPostID++
	newPost.CreatedAt = time.Now()
	newPost.UpdatedAt = time.Now()

	// 添加到文章列表
	posts = append(posts, newPost)

	sendJSONResponse(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "文章创建成功",
		Data:    newPost,
	})
}

// 更新文章
func updatePostHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的文章 ID")
		return
	}

	// 查找文章
	postIndex := -1
	for i, post := range posts {
		if post.ID == id {
			postIndex = i
			break
		}
	}

	if postIndex == -1 {
		sendErrorResponse(w, http.StatusNotFound, "文章不存在")
		return
	}

	var updateData Post
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "JSON 解析失败")
		return
	}

	// 更新文章
	posts[postIndex].Title = updateData.Title
	posts[postIndex].Content = updateData.Content
	posts[postIndex].Author = updateData.Author
	posts[postIndex].Tags = updateData.Tags
	posts[postIndex].Published = updateData.Published
	posts[postIndex].UpdatedAt = time.Now()

	sendSuccessResponse(w, "文章更新成功", posts[postIndex])
}

// 删除文章
func deletePostHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的文章 ID")
		return
	}

	// 查找并删除文章
	for i, post := range posts {
		if post.ID == id {
			posts = append(posts[:i], posts[i+1:]...)

			// 同时删除相关评论
			var remainingComments []Comment
			for _, comment := range comments {
				if comment.PostID != id {
					remainingComments = append(remainingComments, comment)
				}
			}
			comments = remainingComments

			sendSuccessResponse(w, "文章删除成功", nil)
			return
		}
	}

	sendErrorResponse(w, http.StatusNotFound, "文章不存在")
}

// 获取文章评论
func getCommentsHandler(w http.ResponseWriter, r *http.Request) {
	// 从 URL 中提取文章 ID
	path := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "comments" {
		sendErrorResponse(w, http.StatusBadRequest, "无效的路径")
		return
	}

	postID, err := strconv.Atoi(parts[0])
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的文章 ID")
		return
	}

	// 检查文章是否存在
	postExists := false
	for _, post := range posts {
		if post.ID == postID {
			postExists = true
			break
		}
	}

	if !postExists {
		sendErrorResponse(w, http.StatusNotFound, "文章不存在")
		return
	}

	// 获取该文章的评论
	var postComments []Comment
	for _, comment := range comments {
		if comment.PostID == postID {
			postComments = append(postComments, comment)
		}
	}

	sendSuccessResponse(w, "获取评论成功", postComments)
}

// 添加评论
func createCommentHandler(w http.ResponseWriter, r *http.Request) {
	// 从 URL 中提取文章 ID
	path := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "comments" {
		sendErrorResponse(w, http.StatusBadRequest, "无效的路径")
		return
	}

	postID, err := strconv.Atoi(parts[0])
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的文章 ID")
		return
	}

	// 检查文章是否存在
	postExists := false
	for _, post := range posts {
		if post.ID == postID {
			postExists = true
			break
		}
	}

	if !postExists {
		sendErrorResponse(w, http.StatusNotFound, "文章不存在")
		return
	}

	var newComment Comment
	if err := json.NewDecoder(r.Body).Decode(&newComment); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "JSON 解析失败")
		return
	}

	// 验证必填字段
	if newComment.Author == "" {
		sendErrorResponse(w, http.StatusBadRequest, "作者不能为空")
		return
	}

	if newComment.Content == "" {
		sendErrorResponse(w, http.StatusBadRequest, "内容不能为空")
		return
	}

	// 设置评论属性
	newComment.ID = nextCommentID
	nextCommentID++
	newComment.PostID = postID
	newComment.CreatedAt = time.Now()

	// 添加到评论列表
	comments = append(comments, newComment)

	sendJSONResponse(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "评论添加成功",
		Data:    newComment,
	})
}

// 删除评论
func deleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/comments/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "无效的评论 ID")
		return
	}

	// 查找并删除评论
	for i, comment := range comments {
		if comment.ID == id {
			comments = append(comments[:i], comments[i+1:]...)
			sendSuccessResponse(w, "评论删除成功", nil)
			return
		}
	}

	sendErrorResponse(w, http.StatusNotFound, "评论不存在")
}

// 路由处理器
func routeHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	method := r.Method

	// API 根路径
	if path == "/api" || path == "/api/" {
		apiRootHandler(w, r)
		return
	}

	// 文章相关路由
	if strings.HasPrefix(path, "/api/posts") {
		if path == "/api/posts" {
			switch method {
			case http.MethodGet:
				getPostsHandler(w, r)
			case http.MethodPost:
				createPostHandler(w, r)
			default:
				sendErrorResponse(w, http.StatusMethodNotAllowed, "方法不允许")
			}
			return
		}

		// 文章评论路由
		if strings.Contains(path, "/comments") {
			switch method {
			case http.MethodGet:
				getCommentsHandler(w, r)
			case http.MethodPost:
				createCommentHandler(w, r)
			default:
				sendErrorResponse(w, http.StatusMethodNotAllowed, "方法不允许")
			}
			return
		}

		// 单个文章路由
		switch method {
		case http.MethodGet:
			getPostHandler(w, r)
		case http.MethodPut:
			updatePostHandler(w, r)
		case http.MethodDelete:
			deletePostHandler(w, r)
		default:
			sendErrorResponse(w, http.StatusMethodNotAllowed, "方法不允许")
		}
		return
	}

	// 评论删除路由
	if strings.HasPrefix(path, "/api/comments/") {
		if method == http.MethodDelete {
			deleteCommentHandler(w, r)
			return
		}
		sendErrorResponse(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 404 处理
	sendErrorResponse(w, http.StatusNotFound, "API 端点不存在")
}

func main() {
	fmt.Println("=== 博客 API 服务器 ===")

	// 初始化数据
	initData()

	// 注册路由
	http.HandleFunc("/api/", loggingMiddleware(corsMiddleware(routeHandler)))
	http.HandleFunc("/api", loggingMiddleware(corsMiddleware(routeHandler)))

	// 健康检查
	http.HandleFunc("/health", loggingMiddleware(corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		sendSuccessResponse(w, "服务健康", map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"posts":     len(posts),
			"comments":  len(comments),
		})
	})))

	// 根路径重定向到 API
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/api", http.StatusSeeOther)
			return
		}
		sendErrorResponse(w, http.StatusNotFound, "页面不存在")
	})

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println()
	fmt.Println("API 端点:")
	fmt.Println("  GET    /api                     - API 信息")
	fmt.Println("  GET    /health                  - 健康检查")
	fmt.Println("  GET    /api/posts               - 获取文章列表")
	fmt.Println("  POST   /api/posts               - 创建文章")
	fmt.Println("  GET    /api/posts/:id           - 获取指定文章")
	fmt.Println("  PUT    /api/posts/:id           - 更新文章")
	fmt.Println("  DELETE /api/posts/:id           - 删除文章")
	fmt.Println("  GET    /api/posts/:id/comments  - 获取文章评论")
	fmt.Println("  POST   /api/posts/:id/comments  - 添加评论")
	fmt.Println("  DELETE /api/comments/:id        - 删除评论")
	fmt.Println()
	fmt.Println("测试命令:")
	fmt.Println("  curl http://localhost:8080/api")
	fmt.Println("  curl http://localhost:8080/api/posts")
	fmt.Println("  curl http://localhost:8080/api/posts/1")
	fmt.Println("  curl -X POST http://localhost:8080/api/posts \\")
	fmt.Println("       -H 'Content-Type: application/json' \\")
	fmt.Println("       -d '{\"title\":\"新文章\",\"content\":\"文章内容\",\"author\":\"作者\"}'")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	log.Fatal(http.ListenAndServe(":8080", nil))
}
