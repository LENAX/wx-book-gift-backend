package sms

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStorage Redis存储实现（用于生产环境）
type RedisStorage struct {
	client *redis.Client
}

// NewRedisStorage 创建Redis存储
func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{
		client: client,
	}
}

// Set 存储验证码
func (r *RedisStorage) Set(ctx context.Context, mobile, code string, expire time.Duration) error {
	key := "sms:code:" + mobile
	return r.client.Set(ctx, key, code, expire).Err()
}

// Get 获取验证码
func (r *RedisStorage) Get(ctx context.Context, mobile string) (string, error) {
	key := "sms:code:" + mobile
	code, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", ErrCodeNotFound
	}
	if err != nil {
		return "", err
	}
	return code, nil
}

// Delete 删除验证码
func (r *RedisStorage) Delete(ctx context.Context, mobile string) error {
	key := "sms:code:" + mobile
	return r.client.Del(ctx, key).Err()
}

// SetRateLimit 设置频率限制标记（已废弃，保留用于兼容）
func (r *RedisStorage) SetRateLimit(ctx context.Context, key string, expire time.Duration) error {
	// 为了兼容，设置为计数1
	_, err := r.IncrRateLimit(ctx, key, expire)
	return err
}

// GetRateLimit 获取频率限制标记（兼容旧接口）
func (r *RedisStorage) GetRateLimit(ctx context.Context, key string) (bool, error) {
	count, err := r.GetRateLimitCount(ctx, key)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// IncrRateLimit 增加频率限制计数
func (r *RedisStorage) IncrRateLimit(ctx context.Context, key string, expire time.Duration) (int64, error) {
	redisKey := "sms:ratelimit:" + key
	count, err := r.client.Incr(ctx, redisKey).Result()
	if err != nil {
		return 0, err
	}
	
	// 如果是第一次设置，设置过期时间
	if count == 1 {
		if err := r.client.Expire(ctx, redisKey, expire).Err(); err != nil {
			return count, err
		}
	}
	
	return count, nil
}

// GetRateLimitCount 获取频率限制计数
func (r *RedisStorage) GetRateLimitCount(ctx context.Context, key string) (int64, error) {
	redisKey := "sms:ratelimit:" + key
	count, err := r.client.Get(ctx, redisKey).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}
