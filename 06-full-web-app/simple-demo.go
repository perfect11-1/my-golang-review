package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

// 简化的数据结构
type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	ViewCount int       `json:"view_count"`
}

type Comment struct {
	ID      int    `json:"id"`
	PostID  int    `json:"post_id"`
	Author  string `json:"author"`
	Content string `json:"content"`
	Created time.Time `json:"created"`
}

// 内存数据存储
var posts = []Post{
	{
		ID:        1,
		Title:     "Go 语言入门指南",
		Content:   "Go 是一种开源的编程语言，它能让构造简单、可靠且高效的软件变得容易。本文将介绍 Go 语言的基本概念和语法特性...",
		Author:    "张三",
		CreatedAt: time.Now().AddDate(0, 0, -2),
		ViewCount: 156,
	},
	{
		ID:        2,
		Title:     "Gin 框架实战教程",
		Content:   "Gin 是一个用 Go 语言编写的 HTTP Web 框架。它是一个类似于 Martini 但拥有更好性能的 API 框架...",
		Author:    "李四",
		CreatedAt: time.Now().AddDate(0, 0, -1),
		ViewCount: 89,
	},
	{
		ID:        3,
		Title:     "GORM 数据库操作详解",
		Content:   "GORM 是 Go 语言的一个优秀的 ORM 库，它提供了友好的 API 来操作数据库...",
		Author:    "王五",
		CreatedAt: time.Now(),
		ViewCount: 42,
	},
}

var comments = []Comment{
	{ID: 1, PostID: 1, Author: "读者A", Content: "写得很好，对新手很有帮助！", Created: time.Now().AddDate(0, 0, -1)},
	{ID: 2, PostID: 1, Author: "读者B", Content: "期待更多关于 Go 的文章", Created: time.Now().AddDate(0, 0, -1)},
	{ID: 3, PostID: 2, Author: "读者C", Content: "Gin 框架确实很好用", Created: time.Now()},
}

// HTML 模板
const indexTemplate = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Blog 演示</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <style>
        .post-card { transition: transform 0.2s; }
        .post-card:hover { transform: translateY(-5px); }
        .navbar-brand { font-weight: bold; }
    </style>
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
        <div class="container">
            <a class="navbar-brand" href="/">🚀 Go Blog 演示</a>
            <div class="navbar-nav ms-auto">
                <a class="nav-link" href="/">首页</a>
                <a class="nav-link" href="/api/posts">API</a>
            </div>
        </div>
    </nav>

    <div class="container my-5">
        <div class="row">
            <div class="col-lg-8">
                <h2 class="mb-4">📚 最新文章</h2>
                {{range .Posts}}
                <div class="card post-card mb-4 shadow-sm">
                    <div class="card-body">
                        <h5 class="card-title">
                            <a href="/posts/{{.ID}}" class="text-decoration-none">{{.Title}}</a>
                        </h5>
                        <p class="card-text text-muted">{{.Content}}</p>
                        <div class="d-flex justify-content-between align-items-center">
                            <small class="text-muted">
                                👤 {{.Author}} | 📅 {{.CreatedAt.Format "2006-01-02"}}
                            </small>
                            <small class="text-muted">
                                👁️ {{.ViewCount}} 次浏览
                            </small>
                        </div>
                    </div>
                </div>
                {{end}}
            </div>
            
            <div class="col-lg-4">
                <div class="card">
                    <div class="card-header bg-primary text-white">
                        📊 网站统计
                    </div>
                    <div class="card-body">
                        <ul class="list-unstyled">
                            <li>📝 文章总数: {{len .Posts}}</li>
                            <li>💬 评论总数: {{.CommentCount}}</li>
                            <li>👥 总浏览量: {{.TotalViews}}</li>
                        </ul>
                    </div>
                </div>
                
                <div class="card mt-4">
                    <div class="card-header bg-success text-white">
                        🎯 学习进度
                    </div>
                    <div class="card-body">
                        <div class="progress mb-2">
                            <div class="progress-bar" style="width: 100%">基础语法 ✅</div>
                        </div>
                        <div class="progress mb-2">
                            <div class="progress-bar" style="width: 100%">数据结构 ✅</div>
                        </div>
                        <div class="progress mb-2">
                            <div class="progress-bar" style="width: 100%">并发编程 ✅</div>
                        </div>
                        <div class="progress mb-2">
                            <div class="progress-bar" style="width: 100%">Web 开发 ✅</div>
                        </div>
                        <div class="progress mb-2">
                            <div class="progress-bar" style="width: 100%">数据库操作 ✅</div>
                        </div>
                        <div class="progress">
                            <div class="progress-bar bg-warning" style="width: 100%">完整应用 ✅</div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <footer class="bg-dark text-light py-4 mt-5">
        <div class="container text-center">
            <p>&copy; 2024 Go Blog 学习演示. 使用原生 Go HTTP 服务器构建</p>
        </div>
    </footer>

    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/js/bootstrap.bundle.min.js"></script>
</body>
</html>
`

const postTemplate = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Post.Title}} - Go Blog</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
        <div class="container">
            <a class="navbar-brand" href="/">🚀 Go Blog 演示</a>
            <div class="navbar-nav ms-auto">
                <a class="nav-link" href="/">返回首页</a>
            </div>
        </div>
    </nav>

    <div class="container my-5">
        <div class="row">
            <div class="col-lg-8">
                <article class="card">
                    <div class="card-body">
                        <h1 class="card-title">{{.Post.Title}}</h1>
                        <div class="text-muted mb-4">
                            👤 {{.Post.Author}} | 📅 {{.Post.CreatedAt.Format "2006-01-02 15:04"}} | 👁️ {{.Post.ViewCount}} 次浏览
                        </div>
                        <div class="card-text">
                            <p>{{.Post.Content}}</p>
                            <p>这是一个使用原生 Go HTTP 服务器构建的博客系统演示。在实际项目中，我们会使用 Gin 框架、GORM 数据库操作、JWT 认证等技术来构建更完整的应用。</p>
                            <h3>主要特性：</h3>
                            <ul>
                                <li>🔧 使用原生 Go HTTP 包</li>
                                <li>📝 文章展示和详情页面</li>
                                <li>💬 评论系统</li>
                                <li>📊 统计信息</li>
                                <li>🎨 响应式设计</li>
                                <li>🚀 RESTful API</li>
                            </ul>
                        </div>
                    </div>
                </article>

                <div class="card mt-4">
                    <div class="card-header">
                        💬 评论 ({{len .Comments}})
                    </div>
                    <div class="card-body">
                        {{range .Comments}}
                        <div class="border-start border-primary ps-3 mb-3">
                            <div class="fw-bold">{{.Author}}</div>
                            <div class="text-muted small">{{.Created.Format "2006-01-02 15:04"}}</div>
                            <div class="mt-2">{{.Content}}</div>
                        </div>
                        {{end}}
                        
                        <div class="mt-4">
                            <h6>添加评论：</h6>
                            <form id="commentForm">
                                <div class="mb-3">
                                    <input type="text" class="form-control" placeholder="你的名字" required>
                                </div>
                                <div class="mb-3">
                                    <textarea class="form-control" rows="3" placeholder="写下你的评论..." required></textarea>
                                </div>
                                <button type="submit" class="btn btn-primary">发表评论</button>
                            </form>
                        </div>
                    </div>
                </div>
            </div>
            
            <div class="col-lg-4">
                <div class="card">
                    <div class="card-header bg-info text-white">
                        🔗 相关文章
                    </div>
                    <div class="card-body">
                        {{range .RelatedPosts}}
                        <div class="mb-2">
                            <a href="/posts/{{.ID}}" class="text-decoration-none">{{.Title}}</a>
                            <small class="text-muted d-block">👁️ {{.ViewCount}} 次浏览</small>
                        </div>
                        {{end}}
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        document.getElementById('commentForm').addEventListener('submit', function(e) {
            e.preventDefault();
            alert('评论功能演示 - 在完整版本中会保存到数据库');
        });
    </script>
</body>
</html>
`

// 处理函数
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(indexTemplate))
	
	totalViews := 0
	for _, post := range posts {
		totalViews += post.ViewCount
	}
	
	data := struct {
		Posts        []Post
		CommentCount int
		TotalViews   int
	}{
		Posts:        posts,
		CommentCount: len(comments),
		TotalViews:   totalViews,
	}
	
	tmpl.Execute(w, data)
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/posts/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	
	var post *Post
	for i := range posts {
		if posts[i].ID == id {
			post = &posts[i]
			posts[i].ViewCount++ // 增加浏览量
			break
		}
	}
	
	if post == nil {
		http.NotFound(w, r)
		return
	}
	
	// 获取评论
	var postComments []Comment
	for _, comment := range comments {
		if comment.PostID == id {
			postComments = append(postComments, comment)
		}
	}
	
	// 获取相关文章
	var relatedPosts []Post
	for _, p := range posts {
		if p.ID != id {
			relatedPosts = append(relatedPosts, p)
		}
	}
	
	tmpl := template.Must(template.New("post").Parse(postTemplate))
	data := struct {
		Post         *Post
		Comments     []Comment
		RelatedPosts []Post
	}{
		Post:         post,
		Comments:     postComments,
		RelatedPosts: relatedPosts,
	}
	
	tmpl.Execute(w, data)
}

func apiPostsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	response := struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    []Post `json:"data"`
	}{
		Success: true,
		Message: "获取文章列表成功",
		Data:    posts,
	}
	
	json.NewEncoder(w).Encode(response)
}

func main() {
	// 路由设置
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/posts/", postHandler)
	http.HandleFunc("/api/posts", apiPostsHandler)
	
	// 静态文件服务（如果需要）
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
	
	fmt.Println("🚀 Go Blog 演示服务器启动成功！")
	fmt.Println("📍 访问地址: http://localhost:8080")
	fmt.Println("📚 API 接口: http://localhost:8080/api/posts")
	fmt.Println("⏹️  按 Ctrl+C 停止服务器")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}

//启动方法：go run sipmle-demo.go