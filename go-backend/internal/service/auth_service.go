package service

import (
	"errors"
	"strings"
	"time"

	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/internal/dto"
	"github.com/magicmopper/mindmosaic/pkg/jwt"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"go.uber.org/zap"
)

// AuthService 提供身份验证相关的业务逻辑
type AuthService struct{}

// Login 处理管理员登录
func (s *AuthService) Login(input dto.LoginInput) (*dto.AuthResponse, error) {
	cfg, err := config.GetConfig()
	if err != nil {
		logger.Error("获取配置失败", zap.Error(err))
		return nil, errors.New("系统配置错误")
	}

	if cfg.AdminUserName != input.Username || cfg.AdminPassword != input.Password {
		logger.Warn("登录失败：用户名或密码错误", zap.String("username", input.Username))
		return nil, errors.New("用户名或密码错误")
	}

	tokenStr, err := jwt.GenerateToken(input.Username, cfg.JWTSecret)
	if err != nil {
		logger.Error("生成 JWT 令牌失败", zap.Error(err))
		return nil, errors.New("登录失败，请稍后重试")
	}

	logger.Info("管理员登录成功", zap.String("username", input.Username))

	return &dto.AuthResponse{
		Token:     tokenStr,
		ExpiresAt: time.Now().Add(30 * time.Minute),
	}, nil
}

// Logout 处理管理员登出
func (s *AuthService) Logout(tokenStr string) error {
	// 从Authorization头中提取令牌
	tokenStr = extractTokenFromHeader(tokenStr)
	if tokenStr == "" {
		return errors.New("未提供有效的令牌")
	}

	// 解析令牌以获取其过期时间
	claims, err := jwt.ParseTokenWithoutValidation(tokenStr)
	if err != nil {
		logger.Warn("解析令牌失败", zap.Error(err))
		return errors.New("无效的令牌")
	}

	// 获取令牌过期时间
	expiryTime := claims.ExpiresAt.Time

	// 将令牌加入黑名单
	if err := jwt.GetGlobalBlacklist().AddToBlacklist(tokenStr, expiryTime); err != nil {
		logger.Error("将令牌加入黑名单失败", zap.Error(err))
		return errors.New("登出失败，请稍后重试")
	}

	logger.Info("用户登出成功", zap.String("username", claims.UserName))
	return nil
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(oldTokenStr string) (*dto.AuthResponse, error) {
	// 从Authorization头中提取令牌
	oldTokenStr = extractTokenFromHeader(oldTokenStr)
	if oldTokenStr == "" {
		return nil, errors.New("未提供有效的令牌")
	}

	// 获取配置
	cfg, err := config.GetConfig()
	if err != nil {
		logger.Error("获取配置失败", zap.Error(err))
		return nil, errors.New("系统配置错误")
	}

	// 验证旧令牌
	claims, err := jwt.ValidateToken(oldTokenStr, cfg.JWTSecret)
	if err != nil {
		logger.Warn("刷新令牌失败：无效的令牌", zap.Error(err))
		return nil, errors.New("无效的令牌")
	}

	// 将旧令牌加入黑名单
	if err := jwt.GetGlobalBlacklist().AddToBlacklist(oldTokenStr, claims.ExpiresAt.Time); err != nil {
		logger.Error("将旧令牌加入黑名单失败", zap.Error(err))
		return nil, errors.New("刷新令牌失败，请稍后重试")
	}

	// 生成新令牌
	newToken, err := jwt.GenerateToken(claims.UserName, cfg.JWTSecret)
	if err != nil {
		logger.Error("生成新令牌失败", zap.Error(err))
		return nil, errors.New("刷新令牌失败，请稍后重试")
	}

	logger.Info("刷新令牌成功", zap.String("username", claims.UserName))
	return &dto.AuthResponse{
		Token:     newToken,
		ExpiresAt: time.Now().Add(30 * time.Minute),
	}, nil
}

// extractTokenFromHeader 从Authorization头中提取令牌
// 格式为：Bearer {token}
func extractTokenFromHeader(header string) string {
	if header == "" {
		return ""
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}

	return parts[1]
}
