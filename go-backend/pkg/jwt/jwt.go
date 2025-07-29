package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

const EXPIRATION = 30 * time.Minute

type Claims struct {
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

// Blacklist 黑名单接口
type Blacklist interface {
	AddToBlacklist(tokenStr string, expiry time.Time) error
	IsBlacklisted(tokenStr string) bool
}

var globalBlacklist Blacklist

// SetGlobalBlacklist 设置全局黑名单实例
func SetGlobalBlacklist(bl Blacklist) {
	globalBlacklist = bl
}

// GetGlobalBlacklist 获取全局黑名单实例
func GetGlobalBlacklist() Blacklist {
	if globalBlacklist == nil {
		// 如果没有设置Redis黑名单，回退到内存黑名单
		return GetBlacklist()
	}
	return globalBlacklist
}

func GenerateToken(username, jwtSecret string) (string, error) {
	claims := Claims{
		UserName: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(EXPIRATION)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func ValidateToken(tokenString, jwtSecret string) (*Claims, error) {
	// 首先检查令牌是否在黑名单中
	if GetGlobalBlacklist().IsBlacklisted(tokenString) {
		return nil, errors.New("token has been revoked")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// ParseTokenWithoutValidation 解析令牌但不验证签名，用于获取令牌的过期时间
func ParseTokenWithoutValidation(tokenString string) (*Claims, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &Claims{})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
