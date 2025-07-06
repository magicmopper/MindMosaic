package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/magicmopper/mindmosaic/internal/db"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/enum"
	"github.com/magicmopper/mindmosaic/internal/model"
	"github.com/magicmopper/mindmosaic/pkg/structutil"
)

type ArticleService struct {
}

func (s *ArticleService) CreateArticle(ctx context.Context, input dto.ArticleInput) (*model.Article, error) {
	now := time.Now()
	article := &model.Article{
		ID:        uuid.New().String(),
		CreatedAt: now,
		UpdatedAt: now,
		ViewCount: 0,
		Status:    input.Status,
	}

	// 使用工具包中的CopyMatchingFields复制匹配字段
	structutil.CopyMatchingFields(input, article)

	// 计算字数
	article.WordCount = len([]rune(input.Content))

	// 处理发布状态
	if input.Status == enum.Published {
		article.PublishedAt = &now
	}

	// 注意：这里仅完成了基本字段的复制
	// 关联的Categories和Tags需要单独处理
	// 通常在实际业务逻辑中，还需要将article保存到数据库，并处理关联关系
	err := db.DB.Create(article).Error
	if err != nil {
		return nil, err
	}

	return article, nil
}

func (s *ArticleService) GetArticleByID(ctx context.Context, id string) (*model.Article, error) {
	var article model.Article
	if err := db.DB.First(&article, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &article, nil
}

func (s *ArticleService) DeleteArticle(ctx context.Context, id string, adminID string) error {
	return nil
}
