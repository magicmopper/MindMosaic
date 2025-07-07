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
		auth.POST("/logout", middleware.AdminAuthRequired(), c.Logout)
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
	// 获取Authorization头
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" {
		response.Error(ctx, response.StatusUnauthorized, response.CodeUnauthorized, "未提供认证令牌")
		return
	}

	// 调用服务处理登出
	err := c.authService.Logout(authHeader)
	if err != nil {
		logger.Warn("登出失败", zap.Error(err))
		response.Error(ctx, response.StatusBadRequest, response.CodeInvalidParams, err.Error())
		return
	}

	// 返回成功响应
	response.Success(ctx, gin.H{"message": "登出成功"})
}

func (c *AuthController) RefreshToken(ctx *gin.Context) {
	// 获取Authorization头
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" {
		response.Error(ctx, response.StatusUnauthorized, response.CodeUnauthorized, "未提供认证令牌")
		return
	}

	// 处理令牌刷新
	authResponse, err := c.authService.RefreshToken(authHeader)
	if err != nil {
		logger.Warn("刷新令牌失败", zap.Error(err))
		response.Error(ctx, response.StatusUnauthorized, response.CodeInvalidToken, err.Error())
		return
	}

	// 返回成功响应
	response.Success(ctx, authResponse)
}
