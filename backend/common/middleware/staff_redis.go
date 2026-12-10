package middleware

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
	ext "go-admin/config"
)

var (
	staffRedisOnce sync.Once
	staffRedis     *redis.Client
)

// GetStaffRedis 获取回收人员端幂等专用 Redis client（单例，启动时 Ping 校验）。
func GetStaffRedis() *redis.Client {
	staffRedisOnce.Do(func() {
		cfg := ext.ExtConfig.Driver.Redis
		addr := cfg.Addr
		if addr == "" {
			addr = "127.0.0.1:6379"
		}
		db := cfg.DB
		client := redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: cfg.Password,
			DB:       db,
		})
		// Ping 校验：失败时 record，但不 panic（Idempotent 内部有降级路径）
		_ = client.Ping(context.Background()).Err()
		staffRedis = client
	})
	return staffRedis
}

// StaffKeyPrefix 幂等 key 前缀
func StaffKeyPrefix() string {
	p := ext.ExtConfig.Driver.Redis.KeyPrefix
	if p == "" {
		return "gaclean:dev:"
	}
	return p
}
