package jwt

import (
	"sync"
	"time"
)

// TokenBlacklist 使用内存存储已失效的令牌
// 在生产环境应考虑使用Redis等持久化存储
type TokenBlacklist struct {
	tokens map[string]time.Time // 令牌 -> 过期时间的映射
	mutex  sync.RWMutex
}

var (
	blacklist *TokenBlacklist
	once      sync.Once
)

// // GetBlacklist 返回单例的黑名单实例
func GetBlacklist() *TokenBlacklist {
	once.Do(func() {
		blacklist = &TokenBlacklist{
			tokens: make(map[string]time.Time),
		}
		//  start clean thread
		go blacklist.periodicCleanup()

	})
	return blacklist
}

// AddToBlacklist 将令牌加入黑名单
// tokenStr: 令牌字符串
// expiry: 令牌过期时间，过期后会从黑名单中移除
func (bl *TokenBlacklist) AddToBlacklist(tokenStr string, expiry time.Time) error {
	bl.mutex.Lock()
	defer bl.mutex.Unlock()
	bl.tokens[tokenStr] = expiry
	return nil
}

// IsBlacklisted 检查令牌是否在黑名单中
func (bl *TokenBlacklist) IsBlacklisted(tokenStr string) bool {
	bl.mutex.Lock()
	defer bl.mutex.Unlock()
	_, exists := bl.tokens[tokenStr]
	return exists
}

// RemoveExpired 移除已过期的令牌
func (bl *TokenBlacklist) RemoveExpired() {
	bl.mutex.Lock()
	defer bl.mutex.Unlock()

	now := time.Now()
	for token, expiry := range bl.tokens {
		if now.After(expiry) {
			delete(bl.tokens, token)
		}
	}
}

// 定期清理过期的令牌
func (bl *TokenBlacklist) periodicCleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		bl.RemoveExpired()
	}
}

// Size 返回当前黑名单中的令牌数量，主要用于测试和监控
func (bl *TokenBlacklist) Size() int {
	bl.mutex.RLock()
	defer bl.mutex.RUnlock()
	return len(bl.tokens)
}
