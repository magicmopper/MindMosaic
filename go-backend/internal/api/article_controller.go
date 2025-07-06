package api

import (
	"github.com/gin-gonic/gin"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/middleware"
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
		// public.GET("", c.ListArticles)
		public.GET("/:id", c.GetArticle)
	}

	admin := router.Group("api/admin/articles")
	admin.Use(middleware.AdminAuthRequired())
	{
		admin.POST("", c.CreateArticle)
		// admin.GET("", c.ListArticles)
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
