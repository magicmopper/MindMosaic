package dto

import (
	"github.com/magicmopper/mindmosaic/internal/model"
	"github.com/magicmopper/mindmosaic/pkg/structutil"
)

// ToArticleResponse 将数据库文章模型转换为普通用户的 API 响应对象
func ToArticleResponse(article *model.Article) *ArticleResponse {
	if article == nil {
		return nil
	}

	resp := &ArticleResponse{}
	structutil.CopyMatchingFields(article, resp)

	// 转换分类
	if len(article.Categories) > 0 {
		resp.Categories = make([]CategoryBrief, len(article.Categories))
		for i, cat := range article.Categories {
			resp.Categories[i] = CategoryBrief{
				ID:   cat.ID,
				Name: cat.Name,
			}
		}
	}

	// 转换标签
	if len(article.Tags) > 0 {
		resp.Tags = make([]TagBrief, len(article.Tags))
		for i, tag := range article.Tags {
			resp.Tags[i] = TagBrief{
				ID:   tag.ID,
				Name: tag.Name,
			}
		}
	}

	return resp
}

// ToAdminArticleResponse 将数据库文章模型转换为管理员的 API 响应对象
func ToAdminArticleResponse(article *model.Article) *AdminArticleResponse {
	if article == nil {
		return nil
	}

	// 先创建基础响应
	baseResp := ToArticleResponse(article)

	// 然后添加管理员可见字段
	return &AdminArticleResponse{
		ArticleResponse: *baseResp,
		Status:          article.Status,
	}
}

// ToArticleBrief 将数据库文章模型转换为普通用户的简要 API 响应对象（用于列表）
func ToArticleBrief(article *model.Article) *ArticleBrief {
	if article == nil {
		return nil
	}

	brief := &ArticleBrief{}
	structutil.CopyMatchingFields(article, brief)

	// 转换分类
	if len(article.Categories) > 0 {
		brief.Categories = make([]CategoryBrief, len(article.Categories))
		for i, cat := range article.Categories {
			brief.Categories[i] = CategoryBrief{
				ID:   cat.ID,
				Name: cat.Name,
			}
		}
	}

	// 转换标签
	if len(article.Tags) > 0 {
		brief.Tags = make([]TagBrief, len(article.Tags))
		for i, tag := range article.Tags {
			brief.Tags[i] = TagBrief{
				ID:   tag.ID,
				Name: tag.Name,
			}
		}
	}
	return brief
}

// ToAdminArticleBrief 将数据库文章模型转换为管理员的简要 API 响应对象
func ToAdminArticleBrief(article *model.Article) *AdminArticleBrief {
	if article == nil {
		return nil
	}

	// 先创建基础简要信息
	baseBrief := ToArticleBrief(article)

	// 然后添加管理员可见字段
	return &AdminArticleBrief{
		ArticleBrief: *baseBrief,
		Status:       article.Status,
	}
}

// ToArticleListResponse 将文章列表和分页信息转换为普通用户的列表响应
func ToArticleListResponse(articles []model.Article, total int64, page, pageSize int) *ArticleListResponse {
	response := &ArticleListResponse{
		Data: make([]ArticleBrief, len(articles)),
		Meta: PaginationMeta{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			LastPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}

	for i, article := range articles {
		articleCopy := article // 创建副本以避免循环变量问题
		response.Data[i] = *ToArticleBrief(&articleCopy)
	}

	return response
}

// ToAdminArticleListResponse 将文章列表和分页信息转换为管理员的列表响应
func ToAdminArticleListResponse(articles []model.Article, total int64, page, pageSize int) *AdminArticleListResponse {
	response := &AdminArticleListResponse{
		Data: make([]AdminArticleBrief, len(articles)),
		Meta: PaginationMeta{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			LastPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}

	for i, article := range articles {
		articleCopy := article // 创建副本以避免循环变量问题
		response.Data[i] = *ToAdminArticleBrief(&articleCopy)
	}

	return response
}
