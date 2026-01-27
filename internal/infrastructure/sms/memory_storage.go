package sms

import (
	"context"
	"sync"
	"time"
)

// MemoryStorage 内存存储实现（用于开发环境）
type MemoryStorage struct {
	mu         sync.RWMutex
	codes      map[string]codeItem
	rateLimits map[string]rateLimitItem
}

type codeItem struct {
	code     string
	expireAt time.Time
}

type rateLimitItem struct {
	count    int64
	expireAt time.Time
}

// NewMemoryStorage 创建内存存储
func NewMemoryStorage() *MemoryStorage {
	storage := &MemoryStorage{
		codes:      make(map[string]codeItem),
		rateLimits: make(map[string]rateLimitItem),
	}
	// 启动清理协程
	go storage.cleanup()
	return storage
}

// Set 存储验证码
func (m *MemoryStorage) Set(ctx context.Context, mobile, code string, expire time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.codes[mobile] = codeItem{
		code:     code,
		expireAt: time.Now().Add(expire),
	}
	return nil
}

// Get 获取验证码
func (m *MemoryStorage) Get(ctx context.Context, mobile string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	item, exists := m.codes[mobile]
	if !exists {
		return "", ErrCodeNotFound
	}
	
	if time.Now().After(item.expireAt) {
		// 已过期，删除
		m.mu.RUnlock()
		m.mu.Lock()
		delete(m.codes, mobile)
		m.mu.Unlock()
		m.mu.RLock()
		return "", ErrCodeExpired
	}
	
	return item.code, nil
}

// Delete 删除验证码
func (m *MemoryStorage) Delete(ctx context.Context, mobile string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	delete(m.codes, mobile)
	return nil
}

// SetRateLimit 设置频率限制标记（已废弃，保留用于兼容）
func (m *MemoryStorage) SetRateLimit(ctx context.Context, key string, expire time.Duration) error {
	// 为了兼容，设置为计数1
	_, err := m.IncrRateLimit(ctx, key, expire)
	return err
}

// GetRateLimit 获取频率限制标记（兼容旧接口）
func (m *MemoryStorage) GetRateLimit(ctx context.Context, key string) (bool, error) {
	count, err := m.GetRateLimitCount(ctx, key)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// IncrRateLimit 增加频率限制计数
func (m *MemoryStorage) IncrRateLimit(ctx context.Context, key string, expire time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	now := time.Now()
	item, exists := m.rateLimits[key]
	
	if !exists || now.After(item.expireAt) {
		// 不存在或已过期，创建新的
		item = rateLimitItem{
			count:    1,
			expireAt: now.Add(expire),
		}
	} else {
		// 存在且未过期，增加计数
		item.count++
	}
	
	m.rateLimits[key] = item
	return item.count, nil
}

// GetRateLimitCount 获取频率限制计数
func (m *MemoryStorage) GetRateLimitCount(ctx context.Context, key string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	item, exists := m.rateLimits[key]
	if !exists {
		return 0, nil
	}
	
	if time.Now().After(item.expireAt) {
		// 已过期，删除
		m.mu.RUnlock()
		m.mu.Lock()
		delete(m.rateLimits, key)
		m.mu.Unlock()
		m.mu.RLock()
		return 0, nil
	}
	
	return item.count, nil
}

// cleanup 定期清理过期数据
func (m *MemoryStorage) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		
		// 清理过期的验证码
		for mobile, item := range m.codes {
			if now.After(item.expireAt) {
				delete(m.codes, mobile)
			}
		}
		
		// 清理过期的频率限制
		for key, item := range m.rateLimits {
			if now.After(item.expireAt) {
				delete(m.rateLimits, key)
			}
		}
		
		m.mu.Unlock()
	}
}
