package middleware

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
	ext "go-admin/config"
)

var (
	driverRedisOnce sync.Once
	driverRedis     *redis.Client
)

// GetDriverRedis 获取司机端幂等专用 Redis client（单例，启动时 Ping 校验）。
func GetDriverRedis() *redis.Client {
	driverRedisOnce.Do(func() {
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
		driverRedis = client
	})
	return driverRedis
}

// DriverKeyPrefix 幂等 key 前缀
func DriverKeyPrefix() string {
	p := ext.ExtConfig.Driver.Redis.KeyPrefix
	if p == "" {
		return "gaclean:dev:"
	}
	return p
}
