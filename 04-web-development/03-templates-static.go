package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 页面数据结构
type PageData struct {
	Title   string
	Message string
	Users   []User
	User    *User
	Time    string
}

// 用户结构体
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// 博客文章结构体
type Post struct {
	ID      int
	Title   string
	Content string
	Author  string
	Date    time.Time
}

// 简单的数据存储
var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 25},
	{ID: 2, Name: "Bob", Email: "bob@example.com", Age: 30},
	{ID: 3, Name: "Charlie", Email: "charlie@example.com", Age: 35},
}

var posts = []Post{
	{ID: 1, Title: "Go 语言入门", Content: "Go 是一门现代化的编程语言...", Author: "Alice", Date: time.Now().AddDate(0, 0, -2)},
	{ID: 2, Title: "Web 开发实践", Content: "使用 Go 进行 Web 开发...", Author: "Bob", Date: time.Now().AddDate(0, 0, -1)},
	{ID: 3, Title: "并发编程", Content: "Go 的并发模型非常优雅...", Author: "Charlie", Date: time.Now()},
}

// 模板函数
var templateFuncs = template.FuncMap{
	"formatDate": func(t time.Time) string {
		return t.Format("2006-01-02 15:04:05")
	},
	"shortDate": func(t time.Time) string {
		return t.Format("2006-01-02")
	},
	"upper": func(s string) string {
		return strings.ToUpper(s)
	},
	"lower": func(s string) string {
		return strings.ToLower(s)
	},
	"truncate": func(s string, length int) string {
		if len(s) <= length {
			return s
		}
		return s[:length] + "..."
	},
	"add": func(a, b int) int {
		return a + b
	},
	"isEven": func(n int) bool {
		return n%2 == 0
	},
}

// 解析模板
func parseTemplates() *template.Template {
	// 创建模板并添加函数
	tmpl := template.New("").Funcs(templateFuncs)

	// 解析所有模板文件
	tmpl, err := tmpl.ParseGlob("templates/*.html")
	if err != nil {
		log.Printf("模板解析错误: %v", err)
		// 如果模板文件不存在，创建内置模板
		return createBuiltinTemplates()
	}

	return tmpl
}

// 创建内置模板（当模板文件不存在时使用）
func createBuiltinTemplates() *template.Template {
	tmpl := template.New("").Funcs(templateFuncs)

	// 基础布局模板
	layoutTemplate := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}} - Go Web 应用</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 20px; background-color: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .header { border-bottom: 1px solid #eee; padding-bottom: 20px; margin-bottom: 20px; }
        .nav { margin: 20px 0; }
        .nav a { margin-right: 15px; color: #007bff; text-decoration: none; }
        .nav a:hover { text-decoration: underline; }
        .user-card { border: 1px solid #ddd; padding: 15px; margin: 10px 0; border-radius: 5px; }
        .post-card { border: 1px solid #ddd; padding: 15px; margin: 15px 0; border-radius: 5px; }
        .form-group { margin: 15px 0; }
        .form-group label { display: block; margin-bottom: 5px; font-weight: bold; }
        .form-group input, .form-group textarea { width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px; }
        .btn { background: #007bff; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; }
        .btn:hover { background: #0056b3; }
        .alert { padding: 15px; margin: 15px 0; border-radius: 4px; }
        .alert-success { background: #d4edda; color: #155724; border: 1px solid #c3e6cb; }
        .alert-error { background: #f8d7da; color: #721c24; border: 1px solid #f5c6cb; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Go Web 应用示例</h1>
            <div class="nav">
                <a href="/">首页</a>
                <a href="/users">用户列表</a>
                <a href="/posts">博客文章</a>
                <a href="/upload">文件上传</a>
                <a href="/form">表单示例</a>
            </div>
        </div>
        {{template "content" .}}
    </div>
</body>
</html>`

	// 首页模板
	indexTemplate := `
{{define "content"}}
<h2>{{.Title}}</h2>
<p>{{.Message}}</p>
<p>当前时间: {{.Time}}</p>

<h3>功能特性</h3>
<ul>
    <li>HTML 模板渲染</li>
    <li>静态文件服务</li>
    <li>用户管理界面</li>
    <li>博客文章展示</li>
    <li>文件上传功能</li>
    <li>表单处理</li>
</ul>
{{end}}`

	// 用户列表模板
	usersTemplate := `
{{define "content"}}
<h2>用户列表</h2>
<p>共有 {{len .Users}} 个用户</p>

{{range $index, $user := .Users}}
<div class="user-card">
    <h3>{{$user.Name}} {{if isEven $user.ID}}(偶数ID){{end}}</h3>
    <p><strong>ID:</strong> {{$user.ID}}</p>
    <p><strong>邮箱:</strong> {{lower $user.Email}}</p>
    <p><strong>年龄:</strong> {{$user.Age}} 岁</p>
    <a href="/user/{{$user.ID}}">查看详情</a>
</div>
{{end}}
{{end}}`

	// 用户详情模板
	userTemplate := `
{{define "content"}}
{{if .User}}
<h2>用户详情</h2>
<div class="user-card">
    <h3>{{upper .User.Name}}</h3>
    <p><strong>ID:</strong> {{.User.ID}}</p>
    <p><strong>邮箱:</strong> {{.User.Email}}</p>
    <p><strong>年龄:</strong> {{.User.Age}} 岁</p>
</div>
<a href="/users">返回用户列表</a>
{{else}}
<div class="alert alert-error">
    <h2>用户不存在</h2>
    <p>请检查用户 ID 是否正确。</p>
    <a href="/users">返回用户列表</a>
</div>
{{end}}
{{end}}`

	// 解析模板
	template.Must(tmpl.New("layout").Parse(layoutTemplate))
	template.Must(tmpl.New("index").Parse(indexTemplate))
	template.Must(tmpl.New("users").Parse(usersTemplate))
	template.Must(tmpl.New("user").Parse(userTemplate))

	return tmpl
}

var templates *template.Template

// 渲染模板
func renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	err := templates.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// 首页处理器
func indexHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:   "首页",
		Message: "欢迎来到 Go Web 应用示例！",
		Time:    time.Now().Format("2006-01-02 15:04:05"),
	}

	renderTemplate(w, "index", data)
}

// 用户列表处理器
func usersHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "用户列表",
		Users: users,
	}

	renderTemplate(w, "users", data)
}

// 用户详情处理器
func userHandler(w http.ResponseWriter, r *http.Request) {
	// 从 URL 路径中提取用户 ID
	path := strings.TrimPrefix(r.URL.Path, "/user/")
	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "无效的用户 ID", http.StatusBadRequest)
		return
	}

	var foundUser *User
	for _, user := range users {
		if user.ID == userID {
			foundUser = &user
			break
		}
	}

	data := PageData{
		Title: "用户详情",
		User:  foundUser,
	}

	renderTemplate(w, "user", data)
}

// 博客文章处理器
func postsHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>博客文章</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .post { border: 1px solid #ddd; padding: 20px; margin: 20px 0; border-radius: 5px; }
        .post-meta { color: #666; font-size: 0.9em; }
    </style>
</head>
<body>
    <h1>博客文章</h1>
    <a href="/">返回首页</a>
    
    {{range .}}
    <div class="post">
        <h2>{{.Title}}</h2>
        <div class="post-meta">
            作者: {{.Author}} | 发布时间: {{.Date.Format "2006-01-02 15:04:05"}}
        </div>
        <p>{{.Content}}</p>
    </div>
    {{end}}
</body>
</html>`

	tmpl, err := template.New("posts").Parse(html)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, posts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// 文件上传页面
func uploadPageHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>文件上传</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .upload-area { border: 2px dashed #ccc; padding: 40px; text-align: center; margin: 20px 0; }
        .form-group { margin: 15px 0; }
        .btn { background: #007bff; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; }
    </style>
</head>
<body>
    <h1>文件上传</h1>
    <a href="/">返回首页</a>
    
    <form action="/upload" method="post" enctype="multipart/form-data">
        <div class="upload-area">
            <p>选择要上传的文件</p>
            <input type="file" name="file" required>
        </div>
        <div class="form-group">
            <label>文件描述:</label>
            <input type="text" name="description" placeholder="可选的文件描述">
        </div>
        <button type="submit" class="btn">上传文件</button>
    </form>
    
    <h2>上传的文件</h2>
    <div id="uploaded-files">
        <!-- 这里可以显示已上传的文件列表 -->
    </div>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// 文件上传处理器
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/upload", http.StatusSeeOther)
		return
	}

	// 解析多部分表单
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "文件太大", http.StatusBadRequest)
		return
	}

	// 获取文件
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "获取文件失败", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 创建上传目录
	uploadDir := "uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.Mkdir(uploadDir, 0755)
	}

	// 创建目标文件
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)
	dst, err := os.Create(filepath.Join(uploadDir, filename))
	if err != nil {
		http.Error(w, "创建文件失败", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// 复制文件内容
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "保存文件失败", http.StatusInternalServerError)
		return
	}

	// 获取文件描述
	description := r.FormValue("description")

	// 返回成功页面
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>上传成功</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .success { background: #d4edda; color: #155724; padding: 15px; border-radius: 4px; }
    </style>
</head>
<body>
    <h1>文件上传成功</h1>
    <div class="success">
        <p><strong>文件名:</strong> %s</p>
        <p><strong>大小:</strong> %d 字节</p>
        <p><strong>保存为:</strong> %s</p>
        %s
    </div>
    <p><a href="/upload">继续上传</a> | <a href="/">返回首页</a></p>
</body>
</html>`,
		handler.Filename,
		handler.Size,
		filename,
		func() string {
			if description != "" {
				return fmt.Sprintf("<p><strong>描述:</strong> %s</p>", description)
			}
			return ""
		}())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// 表单示例处理器
func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// 显示表单
		html := `
<!DOCTYPE html>
<html>
<head>
    <title>表单示例</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .form-group { margin: 15px 0; }
        .form-group label { display: block; margin-bottom: 5px; font-weight: bold; }
        .form-group input, .form-group select, .form-group textarea { 
            width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px; 
        }
        .btn { background: #007bff; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; }
    </style>
</head>
<body>
    <h1>表单示例</h1>
    <a href="/">返回首页</a>
    
    <form method="POST" action="/form">
        <div class="form-group">
            <label>姓名:</label>
            <input type="text" name="name" required>
        </div>
        
        <div class="form-group">
            <label>邮箱:</label>
            <input type="email" name="email" required>
        </div>
        
        <div class="form-group">
            <label>年龄:</label>
            <input type="number" name="age" min="1" max="120">
        </div>
        
        <div class="form-group">
            <label>性别:</label>
            <select name="gender">
                <option value="">请选择</option>
                <option value="male">男</option>
                <option value="female">女</option>
                <option value="other">其他</option>
            </select>
        </div>
        
        <div class="form-group">
            <label>兴趣爱好:</label>
            <input type="checkbox" name="hobbies" value="reading"> 阅读
            <input type="checkbox" name="hobbies" value="music"> 音乐
            <input type="checkbox" name="hobbies" value="sports"> 运动
            <input type="checkbox" name="hobbies" value="travel"> 旅行
        </div>
        
        <div class="form-group">
            <label>自我介绍:</label>
            <textarea name="bio" rows="4" placeholder="请简单介绍一下自己..."></textarea>
        </div>
        
        <button type="submit" class="btn">提交</button>
    </form>
</body>
</html>`

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
		return
	}

	if r.Method == http.MethodPost {
		// 处理表单提交
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "表单解析失败", http.StatusBadRequest)
			return
		}

		// 获取表单数据
		name := r.FormValue("name")
		email := r.FormValue("email")
		age := r.FormValue("age")
		gender := r.FormValue("gender")
		hobbies := r.Form["hobbies"]
		bio := r.FormValue("bio")

		// 显示提交结果
		html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>表单提交结果</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .result { background: #f8f9fa; padding: 20px; border-radius: 4px; border: 1px solid #dee2e6; }
    </style>
</head>
<body>
    <h1>表单提交结果</h1>
    <div class="result">
        <p><strong>姓名:</strong> %s</p>
        <p><strong>邮箱:</strong> %s</p>
        <p><strong>年龄:</strong> %s</p>
        <p><strong>性别:</strong> %s</p>
        <p><strong>兴趣爱好:</strong> %s</p>
        <p><strong>自我介绍:</strong> %s</p>
        <p><strong>提交时间:</strong> %s</p>
    </div>
    <p><a href="/form">重新填写</a> | <a href="/">返回首页</a></p>
</body>
</html>`,
			name,
			email,
			age,
			gender,
			strings.Join(hobbies, ", "),
			bio,
			time.Now().Format("2006-01-02 15:04:05"))

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
		return
	}

	http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
}

func main() {
	fmt.Println("=== Go 模板和静态文件服务学习 ===")

	// 初始化模板
	templates = parseTemplates()

	// 创建必要的目录
	os.MkdirAll("static", 0755)
	os.MkdirAll("uploads", 0755)

	// 注册路由
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/user/", userHandler)
	http.HandleFunc("/posts", postsHandler)
	http.HandleFunc("/upload", uploadPageHandler)
	http.HandleFunc("/upload-handler", uploadHandler)
	http.HandleFunc("/form", formHandler)

	// 静态文件服务
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println()
	fmt.Println("可用的页面:")
	fmt.Println("  GET  /           - 首页")
	fmt.Println("  GET  /users      - 用户列表")
	fmt.Println("  GET  /user/{id}  - 用户详情")
	fmt.Println("  GET  /posts      - 博客文章")
	fmt.Println("  GET  /upload     - 文件上传页面")
	fmt.Println("  POST /upload     - 文件上传处理")
	fmt.Println("  GET  /form       - 表单示例")
	fmt.Println("  POST /form       - 表单提交处理")
	fmt.Println("       /static/    - 静态文件")
	fmt.Println("       /uploads/   - 上传文件")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	log.Fatal(http.ListenAndServe(":8080", nil))
}
