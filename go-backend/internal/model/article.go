package model

import (
	"time"

	"github.com/magicmopper/mindmosaic/internal/enum"
)

// Article 表示博客文章模型
type Article struct {
	ID            string             `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Title         string             `json:"title" gorm:"type:varchar(200);not null"`
	Content       string             `json:"content" gorm:"type:text;not null"`
	Summary       string             `json:"summary,omitempty" gorm:"type:varchar(500)"`
	CoverImageURL string             `json:"cover_image_url,omitempty" gorm:"type:varchar(255)"`
	ViewCount     int                `json:"view_count" gorm:"default:0"`
	WordCount     int                `json:"word_count" gorm:"default:0"`
	CreatedAt     time.Time          `json:"created_at" gorm:"not null"`
	UpdatedAt     time.Time          `json:"updated_at" gorm:"not null"`
	PublishedAt   *time.Time         `json:"published_at,omitempty"`
	Status        enum.ArticleStatus `json:"status" gorm:"default:0"`

	// 关联
	Categories []Category `json:"categories,omitempty" gorm:"many2many:article_category"`
	Tags       []Tag      `json:"tags,omitempty" gorm:"many2many:article_tag;"`
	Comments   []Comment  `json:"comments,omitempty" gorm:"foreignKey:ArticleID"`
}

func (Article) TableName() string {
	return "article"
}
