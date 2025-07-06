package api

import (
	"github.com/gin-gonic/gin"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/internal/service"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"github.com/magicmopper/mindmosaic/pkg/response"
	"go.uber.org/zap"
)

type AuthController struct {
	authService service.AuthServiceInterface
}

func NewAuthController(authService service.AuthServiceInterface) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

func (c *AuthController) RegisterRoutes(router *gin.Engine) {
	auth := router.Group("/api/auth")
	{
		auth.POST("/login", c.Login)
		auth.POST("/logout", c.Logout)
		auth.POST("/refresh", c.RefreshToken)
	}

}

func (c *AuthController) Login(ctx *gin.Context) {
	// 解析请求数据
	var input dto.LoginInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		logger.Warn("登录请求数据无效", zap.Error(err))
		response.BadRequest(ctx, "无效的登录请求")
		return
	}

	// 处理登录
	authResponse, err := c.authService.Login(input)
	if err != nil {
		response.Error(ctx, response.StatusUnauthorized, response.CodeInvalidCredentials, err.Error())
		return
	}

	// 返回成功响应
	response.Success(ctx, authResponse)

}

func (c *AuthController) Logout(ctx *gin.Context) {

}

func (c *AuthController) RefreshToken(ctx *gin.Context) {

}
