package middleware

import (
	// "time"

	"strings"

	"github.com/gin-gonic/gin"
	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/pkg/jwt"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"github.com/magicmopper/mindmosaic/pkg/response"
	"go.uber.org/zap"
)

// const tokenInactivityTimeout = 30 * time.Minute

func AdminAuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, response.StatusUnauthorized, response.CodeUnauthorized, "未提供认证令牌")
			c.Abort()
			return
		}

		// 解析令牌
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Error(c, response.StatusUnauthorized, response.CodeUnauthorized, "认证格式无效")
			c.Abort()
			return
		}
		tokenStr := parts[1]

		// 获取配置
		cfg, err := config.GetConfig()
		if err != nil {
			logger.Error("获取配置失败", zap.Error(err))
			response.Error(c, response.StatusInternalServerError, response.CodeInternalError, "系统配置错误")
			c.Abort()
			return
		}

		_, err = jwt.ValidateToken(tokenStr, cfg.JWTSecret)
		if err != nil {
			logger.Warn("无效的认证令牌", zap.String("token", tokenStr), zap.Error(err))
			response.Error(c, response.StatusUnauthorized, response.CodeInvalidToken, "无效的认证令牌")
			c.Abort()
			return
		}

		c.Next()
	}
}
