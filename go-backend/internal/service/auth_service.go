package service

import (
	"errors"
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

	

	return nil

}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(oldTokenStr string) (*dto.AuthResponse, error) {


	return nil, nil

}
