package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/model"
	"github.com/magicmopper/mindmosaic/pkg/structutil"
)

type ArticleService struct{}

func (*ArticleService) CreateArticle(ctx context.Context, input dto.ArticleInput, adminID string) (*model.Article, error) {
	now := time.Now()
	article := &model.Article{
		ID:          uuid.New().String(),
		CreatedAt:   now,
		UpdatedAt:   now,
		ViewCount:   0,
		IsPublished: input.IsPublished,
	}

	// 使用工具包中的CopyMatchingFields复制匹配字段
	structutil.CopyMatchingFields(input, article)

	// 计算字数
	article.WordCount = len([]rune(input.Content))

	// 处理发布状态
	if input.IsPublished {
		article.PublishedAt = &now
	}

	// 注意：这里仅完成了基本字段的复制
	// 关联的Categories和Tags需要单独处理
	// 通常在实际业务逻辑中，还需要将article保存到数据库，并处理关联关系

	return article, nil
}
