// 文章数据模型
package models

import (
	"time"

	"gorm.io/gorm"
)

// Post 文章模型
type Post struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"size:200;not null" json:"title" validate:"required,min=5,max=200"`
	Slug        string         `gorm:"uniqueIndex;size:250" json:"slug"`
	Content     string         `gorm:"type:text" json:"content" validate:"required,min=10"`
	Excerpt     string         `gorm:"size:500" json:"excerpt"`
	AuthorID    uint           `gorm:"not null;index" json:"author_id"`
	CategoryID  uint           `gorm:"index" json:"category_id"`
	Status      string         `gorm:"size:20;default:draft" json:"status" validate:"oneof=draft published archived"`
	Featured    bool           `gorm:"default:false" json:"featured"`
	ViewCount   int            `gorm:"default:0" json:"view_count"`
	LikeCount   int            `gorm:"default:0" json:"like_count"`
	PublishedAt *time.Time     `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联关系
	Author   User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Category Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags     []Tag     `gorm:"many2many:post_tags;" json:"tags,omitempty"`
	Comments []Comment `gorm:"foreignKey:PostID" json:"comments,omitempty"`
}

// Category 分类模型
type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null;uniqueIndex" json:"name" validate:"required,max=100"`
	Slug        string    `gorm:"uniqueIndex;size:120" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	Color       string    `gorm:"size:7;default:#007bff" json:"color" validate:"hexcolor"`
	PostCount   int       `gorm:"default:0" json:"post_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联关系
	Posts []Post `gorm:"foreignKey:CategoryID" json:"posts,omitempty"`
}

// Tag 标签模型
type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:50;not null" json:"name" validate:"required,max=50"`
	Slug      string    `gorm:"uniqueIndex;size:60" json:"slug"`
	Color     string    `gorm:"size:7;default:#6c757d" json:"color" validate:"hexcolor"`
	PostCount int       `gorm:"default:0" json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联关系
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`
}

// PostCreateRequest 文章创建请求
type PostCreateRequest struct {
	Title      string `json:"title" validate:"required,min=5,max=200"`
	Content    string `json:"content" validate:"required,min=10"`
	Excerpt    string `json:"excerpt" validate:"max=500"`
	CategoryID uint   `json:"category_id" validate:"required"`
	TagIDs     []uint `json:"tag_ids"`
	Status     string `json:"status" validate:"oneof=draft published"`
	Featured   bool   `json:"featured"`
}

// PostUpdateRequest 文章更新请求
type PostUpdateRequest struct {
	Title      string `json:"title" validate:"min=5,max=200"`
	Content    string `json:"content" validate:"min=10"`
	Excerpt    string `json:"excerpt" validate:"max=500"`
	CategoryID uint   `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
	Status     string `json:"status" validate:"oneof=draft published archived"`
	Featured   bool   `json:"featured"`
}

// PostListResponse 文章列表响应
type PostListResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Excerpt     string     `json:"excerpt"`
	AuthorID    uint       `json:"author_id"`
	AuthorName  string     `json:"author_name"`
	CategoryID  uint       `json:"category_id"`
	Category    string     `json:"category"`
	Status      string     `json:"status"`
	Featured    bool       `json:"featured"`
	ViewCount   int        `json:"view_count"`
	LikeCount   int        `json:"like_count"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// PostDetailResponse 文章详情响应
type PostDetailResponse struct {
	PostListResponse
	Content  string            `json:"content"`
	Tags     []Tag             `json:"tags"`
	Comments []CommentResponse `json:"comments"`
}

// BeforeCreate GORM 钩子：创建前
func (p *Post) BeforeCreate(tx *gorm.DB) error {
	// 设置默认值
	if p.Status == "" {
		p.Status = "draft"
	}

	// 生成摘要
	if p.Excerpt == "" {
		p.Excerpt = generateExcerpt(p.Content, 200)
	}

	// 生成 slug
	if p.Slug == "" {
		p.Slug = generateSlug(p.Title)
	}

	return nil
}

// BeforeUpdate GORM 钩子：更新前
func (p *Post) BeforeUpdate(tx *gorm.DB) error {
	// 如果状态改为已发布且发布时间为空，设置发布时间
	if p.Status == "published" && p.PublishedAt == nil {
		now := time.Now()
		p.PublishedAt = &now
	}

	// 重新生成摘要
	if p.Excerpt == "" {
		p.Excerpt = generateExcerpt(p.Content, 200)
	}

	return nil
}

// IsPublished 检查是否已发布
func (p *Post) IsPublished() bool {
	return p.Status == "published"
}

// CanEdit 检查是否可以编辑
func (p *Post) CanEdit(userID uint, isAdmin bool) bool {
	return isAdmin || p.AuthorID == userID
}

// ToListResponse 转换为列表响应格式
func (p *Post) ToListResponse() PostListResponse {
	authorName := ""
	if p.Author.ID != 0 {
		authorName = p.Author.GetDisplayName()
	}

	categoryName := ""
	if p.Category.ID != 0 {
		categoryName = p.Category.Name
	}

	return PostListResponse{
		ID:          p.ID,
		Title:       p.Title,
		Slug:        p.Slug,
		Excerpt:     p.Excerpt,
		AuthorID:    p.AuthorID,
		AuthorName:  authorName,
		CategoryID:  p.CategoryID,
		Category:    categoryName,
		Status:      p.Status,
		Featured:    p.Featured,
		ViewCount:   p.ViewCount,
		LikeCount:   p.LikeCount,
		PublishedAt: p.PublishedAt,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// ToDetailResponse 转换为详情响应格式
func (p *Post) ToDetailResponse() PostDetailResponse {
	listResp := p.ToListResponse()

	var comments []CommentResponse
	for _, comment := range p.Comments {
		comments = append(comments, comment.ToResponse())
	}

	return PostDetailResponse{
		PostListResponse: listResp,
		Content:          p.Content,
		Tags:             p.Tags,
		Comments:         comments,
	}
}

// BeforeCreate GORM 钩子：分类创建前
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.Slug == "" {
		c.Slug = generateSlug(c.Name)
	}
	return nil
}

// BeforeCreate GORM 钩子：标签创建前
func (t *Tag) BeforeCreate(tx *gorm.DB) error {
	if t.Slug == "" {
		t.Slug = generateSlug(t.Name)
	}
	return nil
}

// 辅助函数：生成摘要
func generateExcerpt(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}
	return content[:maxLength] + "..."
}

// 辅助函数：生成 slug
func generateSlug(title string) string {
	// 简单的 slug 生成，实际项目中可能需要更复杂的处理
	// 这里只是示例，可以使用第三方库如 gosimple/slug
	return title // 简化处理
}

// TableName 指定表名
func (Post) TableName() string {
	return "posts"
}

func (Category) TableName() string {
	return "categories"
}

func (Tag) TableName() string {
	return "tags"
}
