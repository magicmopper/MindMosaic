package service

import (
	"context"

	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/model"
)

// ArticleServiceInterface 定义文章服务的接口
type ArticleServiceInterface interface {
	// CreateArticle 创建新文章
	CreateArticle(ctx context.Context, input dto.ArticleInput, adminID string) (*model.Article, error)

	// // GetArticleByID 根据ID获取文章
	// GetArticleByID(ctx context.Context, id string) (*model.Article, error)

	// // UpdateArticle 更新文章
	// UpdateArticle(ctx context.Context, id string, input dto.ArticleInput, adminID string) (*model.Article, error)

	// // DeleteArticle 删除文章
	// DeleteArticle(ctx context.Context, id string, adminID string) error

	// // ListArticles 获取文章列表（支持分页和筛选）
	// ListArticles(ctx context.Context, page, pageSize int, onlyPublished bool, categoryID, tagID string) ([]model.Article, int64, error)
}
