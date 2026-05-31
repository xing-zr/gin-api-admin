package redis

import (
	"github.com/xing-zr/gin-api-admin/config"
	"log"

	"github.com/go-redis/redis"
)

var Redis *redis.Client

func Init() {
	// 默认库
	Redis = conn(config.Conf.Redis.DefaultDB)
}

// conn 连接
func conn(dbIndex int) *redis.Client {
	var r *redis.Client
	if len(config.Conf.Redis.SentinelAddrs) == 0 {
		// 直接连接
		r = redis.NewClient(&redis.Options{
			Addr:     config.Conf.Redis.Host,
			Password: config.Conf.Redis.Password,
			DB:       dbIndex,
		})
	} else {
		// 哨兵链接
		r = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    config.Conf.Redis.SentinelService,
			SentinelAddrs: config.Conf.Redis.SentinelAddrs,
			Password:      config.Conf.Redis.Password,
			DB:            dbIndex,
		})
	}

	err := r.Ping().Err()
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	return r
}

// GetRedisMasterHost 获取Redis主机地址
func GetRedisMasterHost() string {
	if len(config.Conf.Redis.SentinelAddrs) == 0 {
		return config.Conf.Redis.Host
	} else {
		for _, sentinelAddr := range config.Conf.Redis.SentinelAddrs {
			sentinel := redis.NewSentinelClient(&redis.Options{
				Addr: sentinelAddr,
			})
			addr, err := sentinel.GetMasterAddrByName(config.Conf.Redis.SentinelService).Result()
			if err == nil {
				return addr[0] + ":" + addr[1]
			}
		}
	}
	return config.Conf.Redis.Host
}
