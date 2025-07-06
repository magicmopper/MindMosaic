package dto

import (
	"time"

	"github.com/magicmopper/mindmosaic/internal/enum"
)

// ArticleInput 表示创建或更新文章的输入数据
type ArticleInput struct {
	Title         string             `json:"title" binding:"required,min=2,max=200" example:"文章标题"`
	Content       string             `json:"content" binding:"required,min=10" example:"# Markdown 格式的文章内容"`
	Summary       string             `json:"summary" binding:"max=500" example:"文章摘要"`
	CoverImageURL string             `json:"cover_image_url" binding:"omitempty,url,max=255" example:"https://example.com/images/cover.jpg"`
	Status        enum.ArticleStatus `json:"status" example:"true"`
	CategoryIDs   []string           `json:"category_ids" binding:"omitempty,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440000\"]"`
	TagNames      []string           `json:"tag_names" binding:"omitempty,dive,min=1,max=50" example:"[\"标签1\", \"标签2\"]"`
}

// ArticleResponse 表示文章的基础 API 响应数据（适用于所有用户）
type ArticleResponse struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Content       string          `json:"content,omitempty"` // 列表时可能不需要完整内容
	Summary       string          `json:"summary,omitempty"`
	CoverImageURL string          `json:"cover_image_url,omitempty"`
	ViewCount     int             `json:"view_count"`
	WordCount     int             `json:"word_count"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	PublishedAt   *time.Time      `json:"published_at,omitempty"`
	Categories    []CategoryBrief `json:"categories,omitempty"`
	Tags          []TagBrief      `json:"tags,omitempty"`
	// 注意：不包含 AdminID 和 IsPublished，避免泄露敏感信息
}

// AdminArticleResponse 表示管理员可见的文章 API 响应数据
type AdminArticleResponse struct {
	ArticleResponse                    // 嵌入基础响应
	Status          enum.ArticleStatus `json:"status"` // 管理员可见字段
}

// ArticleBrief 表示文章的简要信息，用于列表展示（适用于所有用户）
type ArticleBrief struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary,omitempty"`
	CoverImageURL string          `json:"cover_image_url,omitempty"`
	ViewCount     int             `json:"view_count"`
	WordCount     int             `json:"word_count"`
	CreatedAt     time.Time       `json:"created_at"`
	PublishedAt   *time.Time      `json:"published_at,omitempty"`
	Categories    []CategoryBrief `json:"categories,omitempty"`
	Tags          []TagBrief      `json:"tags,omitempty"`
}

// AdminArticleBrief 表示管理员可见的文章简要信息
type AdminArticleBrief struct {
	ArticleBrief                    // 嵌入基础简要信息
	Status       enum.ArticleStatus `json:"status"` // 管理员可见字段
}

// CategoryBrief 表示分类的简要信息
type CategoryBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TagBrief 表示标签的简要信息
type TagBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ArticleListResponse 表示普通用户的文章列表响应
type ArticleListResponse struct {
	Data []ArticleBrief `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// AdminArticleListResponse 表示管理员的文章列表响应
type AdminArticleListResponse struct {
	Data []AdminArticleBrief `json:"data"`
	Meta PaginationMeta      `json:"meta"`
}

// PaginationMeta 表示分页元数据
type PaginationMeta struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	LastPage int   `json:"last_page"`
}
