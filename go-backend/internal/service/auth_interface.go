package service

import "github.com/magicmopper/mindmosaic/internal/dto"

// AuthServiceInterface 定义认证服务的接口
type AuthServiceInterface interface {
	// Login 处理管理员登录
	Login(input dto.LoginInput) (*dto.AuthResponse, error)

	// Logout 处理管理员登出
	Logout(tokenStr string) error

	// RefreshToken 刷新令牌
	RefreshToken(oldTokenStr string) (*dto.AuthResponse, error)
}
