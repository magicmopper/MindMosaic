package jwt

import (
	"context"
	"time"

	"github.com/magicmopper/mindmosaic/internal/cache"
	"go.uber.org/zap"
)

const (
	blacklistKeyPrefix = "jwt:blacklist:"
	blacklistSetKey    = "jwt:blacklist_set"
)

// RedisTokenBlacklist 使用Redis存储已失效的令牌
type RedisTokenBlacklist struct {
	cache  cache.Cache
	logger *zap.Logger
}

// NewRedisTokenBlacklist 创建一个新的Redis黑名单实例
func NewRedisTokenBlacklist(cache cache.Cache, logger *zap.Logger) *RedisTokenBlacklist {
	return &RedisTokenBlacklist{
		cache:  cache,
		logger: logger,
	}
}

// AddToBlacklist 将令牌加入Redis黑名单
func (rbl *RedisTokenBlacklist) AddToBlacklist(tokenStr string, expiry time.Time) error {
	ctx := context.Background()

	// 计算TTL
	ttl := time.Until(expiry)
	if ttl <= 0 {
		// 如果已经过期，不需要加入黑名单
		return nil
	}

	// 将令牌加入集合
	key := blacklistKeyPrefix + tokenStr
	if err := rbl.cache.Set(ctx, key, "1", ttl); err != nil {
		rbl.logger.Error("Failed to add token to blacklist",
			zap.String("token", tokenStr[:10]+"..."),
			zap.Error(err))
		return err
	}

	// 同时加入到集合中便于管理
	if err := rbl.cache.SAdd(ctx, blacklistSetKey, tokenStr); err != nil {
		rbl.logger.Warn("Failed to add token to blacklist set",
			zap.String("token", tokenStr[:10]+"..."),
			zap.Error(err))
	}

	// 为集合设置过期时间
	rbl.cache.Expire(ctx, blacklistSetKey, 24*time.Hour)

	rbl.logger.Debug("Token added to blacklist",
		zap.String("token", tokenStr[:10]+"..."),
		zap.Duration("ttl", ttl))

	return nil
}

// IsBlacklisted 检查令牌是否在Redis黑名单中
func (rbl *RedisTokenBlacklist) IsBlacklisted(tokenStr string) bool {
	ctx := context.Background()

	key := blacklistKeyPrefix + tokenStr
	exists, err := rbl.cache.Exists(ctx, key)
	if err != nil {
		rbl.logger.Error("Failed to check token blacklist status",
			zap.String("token", tokenStr[:10]+"..."),
			zap.Error(err))
		// 在出错时，保守地认为令牌未被拉黑
		return false
	}

	return exists > 0
}

// RemoveFromBlacklist 从黑名单中移除令牌（可选功能）
func (rbl *RedisTokenBlacklist) RemoveFromBlacklist(tokenStr string) error {
	ctx := context.Background()

	key := blacklistKeyPrefix + tokenStr
	if err := rbl.cache.Del(ctx, key); err != nil {
		rbl.logger.Error("Failed to remove token from blacklist",
			zap.String("token", tokenStr[:10]+"..."),
			zap.Error(err))
		return err
	}

	// 从集合中移除
	rbl.cache.SRem(ctx, blacklistSetKey, tokenStr)

	return nil
}

// Size 返回当前黑名单中的令牌数量估计值
func (rbl *RedisTokenBlacklist) Size() int64 {
	ctx := context.Background()

	// 这个方法可能不够精确，因为Redis中的键可能已过期但还未被清理
	// 这里返回集合中的数量作为估计值
	count, err := rbl.cache.SCard(ctx, blacklistSetKey)
	if err != nil {
		rbl.logger.Warn("Failed to get blacklist size", zap.Error(err))
		return 0
	}

	return count
}
