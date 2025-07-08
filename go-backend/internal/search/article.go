package search

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/internal/enum"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	meilisearch "github.com/meilisearch/meilisearch-go"
	"go.uber.org/zap"
)

// ArticleIndex 表示文章在 Meilisearch 中的索引结构
type ArticleIndex struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Content     string             `json:"content"`
	Summary     string             `json:"summary,omitempty"`
	Categories  []string           `json:"categories,omitempty"`
	Tags        []string           `json:"tags,omitempty"`
	WordCount   int                `json:"word_count"`
	ViewCount   int                `json:"view_count"`
	Status      enum.ArticleStatus `json:"status"`
	PublishedAt *time.Time         `json:"published_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// IndexArticle 将文章索引到 Meilisearch
func IndexArticle(ctx context.Context, article ArticleIndex) error {
	if Client == nil {
		return fmt.Errorf("meilisearch 客户端未初始化")
	}

	// 获取索引名称
	cfg, err := config.GetConfig()
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}

	// 获取索引
	index := Client.Index(cfg.SearchIndex)

	// 添加或更新文档
	_, err = index.AddDocuments([]ArticleIndex{article})
	if err != nil {
		return fmt.Errorf("索引文章失败: %w", err)
	}

	logger.Info("文章已成功索引", zap.String("文章ID", article.ID))
	return nil
}

// DeleteArticle 从 Meilisearch 中删除文章
func DeleteArticle(ctx context.Context, articleID string) error {
	if Client == nil {
		return fmt.Errorf("meilisearch 客户端未初始化")
	}

	// 获取索引名称
	cfg, err := config.GetConfig()
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}

	// 获取索引
	index := Client.Index(cfg.SearchIndex)

	// 删除文档
	_, err = index.DeleteDocument(articleID)
	if err != nil {
		// 如果是文档不存在的错误，可以忽略
		if strings.Contains(err.Error(), "document_not_found") {
			logger.Info("文章不存在于索引中，无需删除", zap.String("文章ID", articleID))
			return nil
		}
		return fmt.Errorf("删除文章索引失败: %w", err)
	}

	logger.Info("文章已从索引中删除", zap.String("文章ID", articleID))
	return nil
}

// SearchArticles 搜索文章
func SearchArticles(ctx context.Context, query string, from, size int) ([]ArticleIndex, int, error) {
	if Client == nil {
		return nil, 0, fmt.Errorf("meilisearch 客户端未初始化")
	}

	// 获取索引名称
	cfg, err := config.GetConfig()
	if err != nil {
		return nil, 0, fmt.Errorf("加载配置失败: %w", err)
	}

	// 获取索引
	index := Client.Index(cfg.SearchIndex)

	// 构建搜索请求
	searchRequest := &meilisearch.SearchRequest{
		Query:                 query,
		Offset:                int64(from),
		Limit:                 int64(size),
		Filter:                "is_published = true",
		Sort:                  []string{"published_at:desc"},
		HighlightPreTag:       "<em>",
		HighlightPostTag:      "</em>",
		AttributesToHighlight: []string{"title", "content"},
	}

	// 执行搜索
	searchResult, err := index.Search(query, searchRequest)
	if err != nil {
		return nil, 0, fmt.Errorf("执行搜索请求失败: %w", err)
	}

	// 解析搜索结果
	articles := make([]ArticleIndex, 0, len(searchResult.Hits))
	for _, hit := range searchResult.Hits {
		var article ArticleIndex

		// 将 map[string]interface{} 转换为 ArticleIndex
		hitMap, ok := hit.(map[string]interface{})
		if !ok {
			logger.Warn("无法解析搜索结果")
			continue
		}

		// 提取基本字段
		id, _ := hitMap["id"].(string)
		title, _ := hitMap["title"].(string)
		content, _ := hitMap["content"].(string)
		summary, _ := hitMap["summary"].(string)
		wordCount, _ := hitMap["word_count"].(float64)
		viewCount, _ := hitMap["view_count"].(float64)
		status, _ := hitMap["status"].(enum.ArticleStatus)

		// 创建文章对象
		article = ArticleIndex{
			ID:        id,
			Title:     title,
			Content:   content,
			Summary:   summary,
			WordCount: int(wordCount),
			ViewCount: int(viewCount),
			Status:    status,
		}

		// 处理日期字段
		if publishedAtStr, ok := hitMap["published_at"].(string); ok && publishedAtStr != "" {
			publishedAt, err := time.Parse(time.RFC3339, publishedAtStr)
			if err == nil {
				article.PublishedAt = &publishedAt
			}
		}

		if createdAtStr, ok := hitMap["created_at"].(string); ok && createdAtStr != "" {
			createdAt, err := time.Parse(time.RFC3339, createdAtStr)
			if err == nil {
				article.CreatedAt = createdAt
			}
		}

		if updatedAtStr, ok := hitMap["updated_at"].(string); ok && updatedAtStr != "" {
			updatedAt, err := time.Parse(time.RFC3339, updatedAtStr)
			if err == nil {
				article.UpdatedAt = updatedAt
			}
		}

		// 处理数组字段
		if categoriesInterface, ok := hitMap["categories"].([]interface{}); ok {
			categories := make([]string, 0, len(categoriesInterface))
			for _, cat := range categoriesInterface {
				if catStr, ok := cat.(string); ok {
					categories = append(categories, catStr)
				}
			}
			article.Categories = categories
		}

		if tagsInterface, ok := hitMap["tags"].([]interface{}); ok {
			tags := make([]string, 0, len(tagsInterface))
			for _, tag := range tagsInterface {
				if tagStr, ok := tag.(string); ok {
					tags = append(tags, tagStr)
				}
			}
			article.Tags = tags
		}

		articles = append(articles, article)
	}

	return articles, int(searchResult.EstimatedTotalHits), nil
}

// RemoveMarkdown 简单移除 Markdown 标记以便索引纯文本
func RemoveMarkdown(md string) string {
	// 这是一个简化版的 Markdown 清理函数
	// 实际应用中可能需要更复杂的处理

	// 移除代码块
	md = strings.ReplaceAll(md, "```", "")

	// 移除图片
	imgRegex := `!\[.*?\]\(.*?\)`
	md = strings.ReplaceAll(md, imgRegex, "")

	// 移除链接，保留文本
	linkRegex := `\[(.*?)\]\(.*?\)`
	md = strings.ReplaceAll(md, linkRegex, "$1")

	// 移除标题符号
	md = strings.ReplaceAll(md, "#", "")

	// 移除强调符号
	md = strings.ReplaceAll(md, "*", "")
	md = strings.ReplaceAll(md, "_", "")

	// 移除引用符号
	md = strings.ReplaceAll(md, ">", "")

	return strings.TrimSpace(md)
}
