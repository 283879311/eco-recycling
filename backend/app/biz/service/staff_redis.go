package service

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"

	"go-admin/config"
)

// staffRedis 扫码绑定流程专用 Redis 单例。
//
// 绑定码是「后台生成、小程序消费」的跨端凭证，必须落在共享存储：
// 进程内存另一端读不到，多实例部署时更是各存各的。
// 连接参数沿用 extend.driver.redis（同一套 Redis），只是 key 前缀分开，
// 便于运维排查与按前缀清理。
var (
	staffRedisOnce sync.Once
	staffRedisCli  *redis.Client
)

func staffRedis() *redis.Client {
	staffRedisOnce.Do(func() {
		cfg := config.ExtConfig.Driver.Redis
		addr := cfg.Addr
		if addr == "" {
			addr = "127.0.0.1:6379"
		}
		staffRedisCli = redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: cfg.Password,
			DB:       cfg.DB,
		})
		// Ping 失败不 panic：调用方按「Redis 不可用」返回明确错误，
		// 不能因为缓存没起来把整个进程带崩。
		_ = staffRedisCli.Ping(context.Background()).Err()
	})
	return staffRedisCli
}

// staffBindKeyPrefix 绑定码 key 前缀。
// 与回收人员端幂等 key 分开，避免两类数据混在一起无法按前缀清理。
func staffBindKeyPrefix() string {
	p := config.ExtConfig.Driver.Redis.KeyPrefix
	if p == "" {
		p = "gaclean:dev:"
	}
	return p + "staff:bind:"
}
