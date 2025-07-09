package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/middleware"
	"github.com/magicmopper/mindmosaic/internal/search"
	"github.com/magicmopper/mindmosaic/internal/service"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"github.com/magicmopper/mindmosaic/pkg/response"
	"go.uber.org/zap"
)

type ArticleController struct {
	articleService service.ArticleServiceInterface
}

func NewArticleController(articleService service.ArticleServiceInterface) *ArticleController {
	return &ArticleController{
		articleService: articleService,
	}
}

func (c *ArticleController) RegisterRouters(router *gin.Engine) {
	public := router.Group("/api/articles")
	{
		public.GET("", c.ListArticles)
		public.GET("/:id", c.GetArticle)
		// 搜索文章
		public.GET("/search", c.SearchArticles)
	}

	admin := router.Group("api/admin/articles")
	admin.Use(middleware.AdminAuthRequired())
	{
		admin.POST("", c.CreateArticle)
		admin.GET("", c.ListArticles)
		admin.PUT("/:id", c.UpdateArticle)
	}
}

func (c *ArticleController) CreateArticle(ctx *gin.Context) {
	// if isAdmin := ctx.GetBool("isAdmin"); !isAdmin {
	// 	response.Unauthorized(ctx, "")
	// }

	var input dto.ArticleInput
	if err := ctx.ShouldBindBodyWithJSON(&input); err != nil {
		logger.Warn("create article failed: Invalid request data", zap.Error(err))
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	article, err := c.articleService.CreateArticle(ctx, input)
	if err != nil {
		logger.Error("create article failed", zap.Error(err))
		response.Error(ctx, response.StatusInternalServerError, response.CodeArticleCreateFailed, "create article failed")
		return
	}

	adminArticleResp := dto.ToAdminArticleBrief(article)
	response.Created(ctx, adminArticleResp)

}

func (c *ArticleController) UpdateArticle(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.BadRequest(ctx, "can not find article id")
		return
	}

	var input dto.ArticleInput
	if err := ctx.ShouldBindBodyWithJSON(&input); err != nil {
		logger.Warn("update article failed: Invalid request data", zap.Error(err))
		response.BadRequest(ctx, "Invalid request data")
	}

	article, err := c.articleService.UpdateArticle(ctx.Request.Context(), id, input, ctx.GetString("AdminID"))
	if err != nil {
		logger.Error("update article failed", zap.Error(err))
		response.Error(ctx, response.StatusInternalServerError, response.CodeArticleUpdateFailed, "update article failed")
		return
	}

	response.Success(ctx, article)
}

func (c *ArticleController) GetArticle(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.BadRequest(ctx, "can not find article id")
		return
	}

	article, err := c.articleService.GetArticleByID(ctx.Request.Context(), id)
	if err != nil {
		response.NotFound(ctx, "article not found")
	}
	response.Success(ctx, article)
}

// ListArticles 获取文章列表
func (c *ArticleController) ListArticles(ctx *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	categoryID := ctx.Query("category_id")
	tagID := ctx.Query("tag_id")

	// 默认只返回已发布的文章
	onlyPublished := true

	// 如果是管理员，可以选择查看所有文章
	adminID := ctx.GetString("AdminID")
	if adminID != "" && ctx.Query("all") == "true" {
		onlyPublished = false
	}

	// 限制分页参数范围
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 获取文章列表
	articles, total, err := c.articleService.ListArticles(
		ctx.Request.Context(),
		page,
		pageSize,
		onlyPublished,
		categoryID,
		tagID,
	)
	if err != nil {
		logger.Error("获取文章列表失败", zap.Error(err))
		response.InternalError(ctx, "获取文章列表失败")
		return
	}

	// 根据用户角色返回不同的响应
	if adminID != "" {
		// 管理员用户可以看到发布状态等敏感信息
		result := dto.ToAdminArticleListResponse(articles, total, page, pageSize)
		response.Success(ctx, result)
	} else {
		// 普通用户看不到敏感信息
		result := dto.ToArticleListResponse(articles, total, page, pageSize)
		response.Success(ctx, result)
	}
}

// SearchArticles 搜索文章API
func (c *ArticleController) SearchArticles(ctx *gin.Context) {
	query := ctx.Query("q")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))

	// 计算偏移量
	from := (page - 1) * size

	// 调用搜索服务
	articles, total, err := search.SearchArticles(ctx, query, from, size)
	if err != nil {
		response.InternalError(ctx, "搜索文章失败")
		return
	}

	response.Success(ctx, gin.H{
		"articles": articles,
		"total":    total,
		"page":     page,
		"size":     size,
	})
}
