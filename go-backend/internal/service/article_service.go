package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/magicmopper/mindmosaic/internal/cache"
	"github.com/magicmopper/mindmosaic/internal/db"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/enum"
	"github.com/magicmopper/mindmosaic/internal/model"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"github.com/magicmopper/mindmosaic/pkg/structutil"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ArticleService struct {
	cache cache.Cache
}

// NewArticleService 创建文章服务实例
func NewArticleService(cache cache.Cache) *ArticleService {
	return &ArticleService{
		cache: cache,
	}
}

const (
	articleCacheKeyPrefix = "article:"
	articleListCacheKey   = "articles:list:"
	articleCacheTTL       = 30 * time.Minute
	listCacheTTL          = 10 * time.Minute
)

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

	err = db.DB.Transaction(func(tx *gorm.DB) error {

		err := tx.Create(article).Error
		if err != nil {
			logger.Error("创建文章失败", zap.Error(err))
			return err
		}

		if len(input.CategoryIDs) > 0 {
			var categories []model.Category
			if err := tx.Where("id IN ?", input.CategoryIDs).Find(&categories).Error; err != nil {
				logger.Error("查询分类失败", zap.Error(err))
				return err
			}

			if len(categories) != len(input.CategoryIDs) {
				return errors.New("some category not exists")
			}

			if err := tx.Model(article).Association("Categries").Replace(categories); err != nil {
				logger.Error("关联文章分类失败", zap.Error(err))
				return err
			}

		}

		// 处理标签关联
		if len(input.TagNames) > 0 {
			var tags []model.Tag
			for _, name := range input.TagNames {
				var tag model.Tag
				// 查找标签，如果不存在则创建
				result := tx.Where("name = ?", name).First(&tag)
				if result.Error != nil {
					if errors.Is(result.Error, gorm.ErrRecordNotFound) {
						// 创建新标签
						tag = model.Tag{
							Name:      name,
							CreatedAt: now,
						}
						if err := tx.Create(&tag).Error; err != nil {
							logger.Error("创建标签失败", zap.String("标签", name), zap.Error(err))
							return err
						}
					} else {
						logger.Error("查询标签失败", zap.String("标签", name), zap.Error(result.Error))
						return result.Error
					}
				}
				tags = append(tags, tag)
			}

			if err := tx.Model(article).Association("Tags").Replace(tags); err != nil {
				logger.Error("关联文章标签失败", zap.Error(err))
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	db.DB.Preload("Categories").Preload("Tags").First(article, article.ID)

	// 清理相关缓存
	s.clearArticleCache(ctx, article.ID)

	return article, nil
}

func (s *ArticleService) UpdateArticle(ctx context.Context, id string, input dto.ArticleInput, adminID string) (*model.Article, error) {
	// 先获取文章
	article, err := s.GetArticleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新文章字段
	article.Title = input.Title
	article.Content = input.Content
	article.Summary = input.Summary
	article.CoverImageURL = input.CoverImageURL
	article.UpdatedAt = time.Now()

	// 处理发布状态变更
	if article.Status != input.Status {
		if article.Status != enum.Published && input.Status == enum.Published {
			// 文章从未发布变为已发布
			now := time.Now()
			article.PublishedAt = &now
		}
		article.Status = input.Status
	}

	// 在事务中处理文章更新和关联
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// 更新文章
		if err := tx.Save(article).Error; err != nil {
			logger.Error("更新文章失败", zap.String("文章ID", id), zap.Error(err))
			return err
		}

		// 处理分类关联
		if input.CategoryIDs != nil {
			var categories []model.Category
			if len(input.CategoryIDs) > 0 {
				if err := tx.Where("id IN ?", input.CategoryIDs).Find(&categories).Error; err != nil {
					logger.Error("查询分类失败", zap.Error(err))
					return err
				}

				if len(categories) != len(input.CategoryIDs) {
					return errors.New("部分分类不存在")
				}
			}

			if err := tx.Model(article).Association("Categories").Replace(categories); err != nil {
				logger.Error("更新文章分类关联失败", zap.String("文章ID", id), zap.Error(err))
				return err
			}
		}

		// 处理标签关联
		if input.TagNames != nil {
			var tags []model.Tag
			for _, name := range input.TagNames {
				var tag model.Tag
				// 查找标签，如果不存在则创建
				result := tx.Where("name = ?", name).First(&tag)
				if result.Error != nil {
					if errors.Is(result.Error, gorm.ErrRecordNotFound) {
						// 创建新标签
						tag = model.Tag{
							Name:      name,
							CreatedAt: time.Now(),
						}
						if err := tx.Create(&tag).Error; err != nil {
							logger.Error("创建标签失败", zap.String("标签", name), zap.Error(err))
							return err
						}
					} else {
						logger.Error("查询标签失败", zap.String("标签", name), zap.Error(result.Error))
						return result.Error
					}
				}
				tags = append(tags, tag)
			}

			if err := tx.Model(article).Association("Tags").Replace(tags); err != nil {
				logger.Error("更新文章标签关联失败", zap.String("文章ID", id), zap.Error(err))
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 重新加载关联的分类和标签
	db.DB.Preload("Categories").Preload("Tags").First(article, article.ID)

	// 清理相关缓存
	s.clearArticleCache(ctx, article.ID)

	return article, nil
}

func (s *ArticleService) GetArticleByID(ctx context.Context, id string) (*model.Article, error) {
	// 先从缓存中查找
	cacheKey := articleCacheKeyPrefix + id
	if s.cache != nil {
		cachedData, err := s.cache.Get(ctx, cacheKey)
		if err == nil && cachedData != "" {
			var article model.Article
			if err := json.Unmarshal([]byte(cachedData), &article); err == nil {
				logger.Debug("从缓存获取文章", zap.String("文章ID", id))
				return &article, nil
			}
		}
	}

	// 从数据库查询
	var article model.Article
	result := db.DB.Preload("Categories").Preload("Tags").First(&article, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		logger.Error("获取文章失败", zap.String("文章ID", id), zap.Error(result.Error))
		return nil, result.Error
	}

	// 将结果存入缓存
	if s.cache != nil {
		if articleData, err := json.Marshal(article); err == nil {
			s.cache.Set(ctx, cacheKey, articleData, articleCacheTTL)
		}
	}

	return &article, nil
}

func (s *ArticleService) ListArticles(ctx context.Context, page, pageSize int, onlyPublished bool, categoryID, tagID string) ([]model.Article, int64, error) {
	// 生成缓存键
	cacheKey := fmt.Sprintf("%s%d_%d_%t_%s_%s", articleListCacheKey, page, pageSize, onlyPublished, categoryID, tagID)

	// 先从缓存中查找
	if s.cache != nil {
		cachedData, err := s.cache.Get(ctx, cacheKey)
		if err == nil && cachedData != "" {
			var result struct {
				Articles []model.Article `json:"articles"`
				Total    int64           `json:"total"`
			}
			if err := json.Unmarshal([]byte(cachedData), &result); err == nil {
				logger.Debug("从缓存获取文章列表", zap.String("cacheKey", cacheKey))
				return result.Articles, result.Total, nil
			}
		}
	}

	var articles []model.Article
	var total int64

	query := db.DB.Model(&model.Article{}).Preload("Categories").Preload("Tags")

	if onlyPublished {
		query.Where("status = ?", enum.Published)
	}

	if categoryID != "" {
		query = query.Joins("JOIN article_category ON article_category.article_id = article.id").Where("article_category.catetory_id = ?", categoryID)
	}

	if tagID != "" {
		query = query.Joins("JOIN article_tag ON article_tag.article_id = article.id").Where("article_tags.tag_id = ?", tagID)
	}

	if err := query.Count(&total).Error; err != nil {
		logger.Error("获取文章总数失败", zap.Error(err))
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&articles).Error; err != nil {
		logger.Error("获取文章列表失败", zap.Error(err))
		return nil, 0, err
	}

	// 将结果存入缓存
	if s.cache != nil {
		result := struct {
			Articles []model.Article `json:"articles"`
			Total    int64           `json:"total"`
		}{
			Articles: articles,
			Total:    total,
		}
		if resultData, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, cacheKey, resultData, listCacheTTL)
		}
	}

	return articles, total, nil
}

func (s *ArticleService) DeleteArticle(ctx context.Context, id string, adminID string) error {
	return nil
}

// clearArticleCache 清理文章相关缓存
func (s *ArticleService) clearArticleCache(ctx context.Context, articleID string) {
	if s.cache == nil {
		return
	}

	// 清理单个文章缓存
	articleKey := articleCacheKeyPrefix + articleID
	s.cache.Del(ctx, articleKey)

	// 清理文章列表缓存（这里简单处理，实际可能需要更精确的清理策略）
	// 由于列表缓存键包含多个参数，这里使用通配符清理不太现实
	// 在实际应用中可能需要更复杂的缓存失效策略
	logger.Debug("清理文章缓存", zap.String("文章ID", articleID))
}
