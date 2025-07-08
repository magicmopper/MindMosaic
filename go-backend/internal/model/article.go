package model

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/magicmopper/mindmosaic/internal/db"
	"github.com/magicmopper/mindmosaic/internal/enum"
	"github.com/magicmopper/mindmosaic/internal/search"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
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

// BeforeCreate 在创建文章前自动生成 UUID 和计算字数
// [GORM Hook] 由 GORM 在 db.Create() 时自动调用
func (a *Article) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}

	// 计算字数
	a.WordCount = countWords(a.Content)

	return nil
}

// BeforeUpdate 在更新文章前更新字数统计
// [GORM Hook] 由 GORM 在 db.Save() 或 db.Update() 时自动调用
func (a *Article) BeforeUpdate(tx *gorm.DB) error {
	// 计算字数
	a.WordCount = countWords(a.Content)

	return nil
}

// AfterCreate 在创建文章后同步到搜索服务
// [GORM Hook] 由 GORM 在 db.Create() 操作完成后自动调用
func (a *Article) AfterCreate(tx *gorm.DB) error {
	logger.Info("创建文章", zap.String("文章ID", a.ID), zap.String("标题", a.Title))
	err := a.syncToSearch(context.Background())
	if err != nil {
		logger.Error("同步文章到搜索服务失败", zap.String("文章ID", a.ID), zap.Error(err))
	}
	return err
}

// AfterUpdate 在更新文章后同步到搜索服务
// [GORM Hook] 由 GORM 在 db.Save() 或 db.Update() 操作完成后自动调用
func (a *Article) AfterUpdate(tx *gorm.DB) error {
	logger.Info("更新文章", zap.String("文章ID", a.ID), zap.String("标题", a.Title))
	err := a.syncToSearch(context.Background())
	if err != nil {
		logger.Error("同步文章到搜索服务失败", zap.String("文章ID", a.ID), zap.Error(err))
	}
	return err
}

// AfterDelete 在删除文章后从搜索服务中删除
// [GORM Hook] 由 GORM 在 db.Delete() 操作完成后自动调用
func (a *Article) AfterDelete(tx *gorm.DB) error {
	logger.Info("删除文章", zap.String("文章ID", a.ID), zap.String("标题", a.Title))
	err := search.DeleteArticle(context.Background(), a.ID)
	if err != nil {
		logger.Error("从搜索服务删除文章失败", zap.String("文章ID", a.ID), zap.Error(err))
	}
	return err
}

// syncToSearch 将文章同步到搜索服务
func (a *Article) syncToSearch(ctx context.Context) error {
	// 准备分类和标签数据
	categories := make([]string, 0, len(a.Categories))
	tags := make([]string, 0, len(a.Tags))

	// 如果关联数据已加载，则使用它们
	if len(a.Categories) > 0 {
		for _, category := range a.Categories {
			categories = append(categories, category.Name)
		}
	} else {
		// 否则，需要手动加载关联数据
		var categoryList []Category
		if err := db.DB.Model(a).Association("Categories").Find(&categoryList); err == nil {
			for _, category := range categoryList {
				categories = append(categories, category.Name)
			}
		}
	}

	if len(a.Tags) > 0 {
		for _, tag := range a.Tags {
			tags = append(tags, tag.Name)
		}
	} else {
		// 否则，需要手动加载关联数据
		var tagList []Tag
		if err := db.DB.Model(a).Association("Tags").Find(&tagList); err == nil {
			for _, tag := range tagList {
				tags = append(tags, tag.Name)
			}
		}
	}

	// 创建搜索文档
	articleIndex := search.ArticleIndex{
		ID:          a.ID,
		Title:       a.Title,
		Content:     search.RemoveMarkdown(a.Content), // 移除 Markdown 标记以便更好地索引
		Summary:     a.Summary,
		Categories:  categories,
		Tags:        tags,
		WordCount:   a.WordCount,
		ViewCount:   a.ViewCount,
		Status:      a.Status,
		PublishedAt: a.PublishedAt,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}

	// 索引到搜索服务
	return search.IndexArticle(ctx, articleIndex)
}

// countWords 计算文本中的字数
func countWords(text string) int {
	// 简单的字数计算方法，可以根据需要优化
	// 对于中文，每个字符算一个字
	// 对于英文，按空格分割计算单词数

	// 移除 Markdown 标记
	cleanText := search.RemoveMarkdown(text)

	// 计算中文字符数
	chineseCount := 0
	for _, r := range cleanText {
		if r >= '\u4e00' && r <= '\u9fff' {
			chineseCount++
		}
	}

	// 计算英文单词数
	englishWords := strings.Fields(cleanText)
	englishCount := len(englishWords)

	// 返回总字数
	return chineseCount + englishCount
}
