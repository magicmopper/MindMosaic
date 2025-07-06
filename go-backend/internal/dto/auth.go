package dto

import (
	"time"
)

// LoginInput 表示登录请求的输入数据
type LoginInput struct {
	Username string `json:"username" binding:"required,min=3,max=50" example:"admin"`
	Password string `json:"password" binding:"required,min=6,max=100" example:"your_password"`
}

// AuthResponse 表示认证 API 的基础响应结构
type AuthResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AdminAuthResponse 表示管理员认证 API 的响应结构
type AdminAuthResponse struct {
	AuthResponse
	Role string `json:"role"` // 例如："admin"
}
