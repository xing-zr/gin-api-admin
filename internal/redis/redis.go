package redis

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
	"github.com/xing-zr/gin-api-admin/config"
)

var Redis *redis.Client

func Init() {
	Redis = conn(config.Conf.Redis.DefaultDB)
}

func conn(dbIndex int) *redis.Client {
	ctx := context.Background()
	var r *redis.Client
	if len(config.Conf.Redis.SentinelAddrs) == 0 {
		r = redis.NewClient(&redis.Options{
			Addr:     config.Conf.Redis.Host,
			Password: config.Conf.Redis.Password,
			DB:       dbIndex,
		})
	} else {
		r = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    config.Conf.Redis.SentinelService,
			SentinelAddrs: config.Conf.Redis.SentinelAddrs,
			Password:      config.Conf.Redis.Password,
			DB:            dbIndex,
		})
	}

	if err := r.Ping(ctx).Err(); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	return r
}

func Close() {
	if Redis == nil {
		return
	}
	_ = Redis.Close()
}

// GetRedisMasterHost 获取Redis主机地址
func GetRedisMasterHost() string {
	ctx := context.Background()
	if len(config.Conf.Redis.SentinelAddrs) == 0 {
		return config.Conf.Redis.Host
	}
	for _, sentinelAddr := range config.Conf.Redis.SentinelAddrs {
		sentinel := redis.NewSentinelClient(&redis.Options{
			Addr: sentinelAddr,
		})
		addr, err := sentinel.GetMasterAddrByName(ctx, config.Conf.Redis.SentinelService).Result()
		_ = sentinel.Close()
		if err == nil && len(addr) >= 2 {
			return addr[0] + ":" + addr[1]
		}
	}
	return config.Conf.Redis.Host
}
