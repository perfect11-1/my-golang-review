// 评论数据模型
package models

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	ParentID  *uint          `gorm:"index" json:"parent_id"` // 支持回复评论
	Content   string         `gorm:"type:text;not null" json:"content" validate:"required,min=1,max=1000"`
	Status    string         `gorm:"size:20;default:approved" json:"status" validate:"oneof=pending approved rejected"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联关系
	Post    Post      `gorm:"foreignKey:PostID" json:"post,omitempty"`
	User    User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Parent  *Comment  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Replies []Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

// CommentCreateRequest 评论创建请求
type CommentCreateRequest struct {
	PostID   uint   `json:"post_id" validate:"required"`
	ParentID *uint  `json:"parent_id"`
	Content  string `json:"content" validate:"required,min=1,max=1000"`
}

// CommentUpdateRequest 评论更新请求
type CommentUpdateRequest struct {
	Content string `json:"content" validate:"required,min=1,max=1000"`
}

// CommentResponse 评论响应
type CommentResponse struct {
	ID         uint              `json:"id"`
	PostID     uint              `json:"post_id"`
	UserID     uint              `json:"user_id"`
	UserName   string            `json:"user_name"`
	UserAvatar string            `json:"user_avatar"`
	ParentID   *uint             `json:"parent_id"`
	Content    string            `json:"content"`
	Status     string            `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	Replies    []CommentResponse `json:"replies,omitempty"`
}

// BeforeCreate GORM 钩子：创建前
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	// 设置默认状态
	if c.Status == "" {
		c.Status = "approved"
	}
	return nil
}

// IsApproved 检查是否已审核通过
func (c *Comment) IsApproved() bool {
	return c.Status == "approved"
}

// CanEdit 检查是否可以编辑
func (c *Comment) CanEdit(userID uint, isAdmin bool) bool {
	return isAdmin || c.UserID == userID
}

// CanDelete 检查是否可以删除
func (c *Comment) CanDelete(userID uint, isAdmin bool) bool {
	return isAdmin || c.UserID == userID
}

// ToResponse 转换为响应格式
func (c *Comment) ToResponse() CommentResponse {
	userName := ""
	userAvatar := ""
	if c.User.ID != 0 {
		userName = c.User.GetDisplayName()
		userAvatar = c.User.Avatar
	}

	var replies []CommentResponse
	for _, reply := range c.Replies {
		replies = append(replies, reply.ToResponse())
	}

	return CommentResponse{
		ID:         c.ID,
		PostID:     c.PostID,
		UserID:     c.UserID,
		UserName:   userName,
		UserAvatar: userAvatar,
		ParentID:   c.ParentID,
		Content:    c.Content,
		Status:     c.Status,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
		Replies:    replies,
	}
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}
