# 第六阶段：完整的 Web 应用项目

## 学习目标

本阶段将构建一个完整的博客系统，整合前面所有学习内容：
- 前后端分离架构
- RESTful API 设计
- 数据库设计和操作
- 用户认证和授权
- 文件上传和处理
- 前端页面渲染
- 部署和配置

## 项目结构

```
06-full-web-app/
├── README.md                 # 项目说明
├── main.go                   # 主程序入口
├── config/                   # 配置文件
│   └── config.go
├── models/                   # 数据模型
│   ├── user.go
│   ├── post.go
│   └── comment.go
├── handlers/                 # API 处理器
│   ├── auth.go
│   ├── user.go
│   ├── post.go
│   └── comment.go
├── middleware/               # 中间件
│   ├── auth.go
│   ├── cors.go
│   └── logger.go
├── services/                 # 业务逻辑
│   ├── auth.go
│   ├── user.go
│   └── post.go
├── utils/                    # 工具函数
│   ├── jwt.go
│   ├── hash.go
│   └── response.go
├── templates/                # HTML 模板
│   ├── layout.html
│   ├── index.html
│   ├── post.html
│   └── admin.html
├── static/                   # 静态文件
│   ├── css/
│   ├── js/
│   └── images/
└── uploads/                  # 上传文件
```

## 功能特性

### 1. 用户系统
- 用户注册和登录
- JWT 身份验证
- 用户资料管理
- 权限控制（管理员/普通用户）

### 2. 博客功能
- 文章发布和编辑
- 文章分类和标签
- 文章搜索和分页
- 评论系统
- 文章点赞和收藏

### 3. 管理后台
- 用户管理
- 文章管理
- 评论管理
- 系统统计

### 4. 前端界面
- 响应式设计
- 文章列表和详情页
- 用户个人中心
- 管理后台界面

## 技术栈

- **后端**: Go + Gin + GORM
- **数据库**: SQLite/PostgreSQL
- **认证**: JWT
- **前端**: HTML + CSS + JavaScript
- **模板引擎**: Go Templates
- **文件上传**: Multipart Form

## 学习重点

1. **项目架构设计**
   - MVC 模式应用
   - 代码分层和模块化
   - 依赖注入和接口设计

2. **API 设计**
   - RESTful API 规范
   - 统一响应格式
   - 错误处理机制

3. **安全性**
   - 密码加密存储
   - JWT 令牌验证
   - CORS 跨域处理
   - SQL 注入防护

4. **性能优化**
   - 数据库查询优化
   - 缓存策略
   - 静态文件处理

5. **部署和运维**
   - 配置管理
   - 日志记录
   - 错误监控

## 运行方式

```bash
# 安装依赖
go mod tidy

# 运行开发服务器
go run main.go

# 访问应用
http://localhost:8080
```

## API 端点

### 认证相关
- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 用户登出
- `GET /api/auth/profile` - 获取用户信息

### 文章相关
- `GET /api/posts` - 获取文章列表
- `GET /api/posts/:id` - 获取文章详情
- `POST /api/posts` - 创建文章
- `PUT /api/posts/:id` - 更新文章
- `DELETE /api/posts/:id` - 删除文章

### 评论相关
- `GET /api/posts/:id/comments` - 获取文章评论
- `POST /api/posts/:id/comments` - 添加评论
- `DELETE /api/comments/:id` - 删除评论

### 管理相关
- `GET /api/admin/stats` - 获取统计信息
- `GET /api/admin/users` - 获取用户列表
- `PUT /api/admin/users/:id` - 更新用户状态

## 前端页面

- `/` - 首页（文章列表）
- `/post/:id` - 文章详情页
- `/login` - 登录页面
- `/register` - 注册页面
- `/profile` - 用户个人中心
- `/admin` - 管理后台

## 学习成果

完成本阶段后，你将掌握：
- 完整的 Web 应用开发流程
- 前后端分离架构设计
- 用户认证和权限管理
- 数据库设计和优化
- API 设计和文档编写
- 前端页面开发
- 项目部署和运维

这是一个综合性的实战项目，将前面所有学习内容融合在一起，是 Go Web 开发的完整实践。