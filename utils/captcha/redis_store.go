package captcha

import (
	"context"
	"time"

	iredis "github.com/xing-zr/gin-api-admin/internal/redis"
)

const captchaKeyPrefix = "admin:captcha:"

var redisCtx = context.Background()

type redisStore struct {
	expiration time.Duration
}

func newRedisStore(expiration time.Duration) *redisStore {
	return &redisStore{expiration: expiration}
}

func (s *redisStore) key(id string) string {
	return captchaKeyPrefix + id
}

func (s *redisStore) Set(id string, value string) error {
	if iredis.Redis == nil {
		return nil
	}
	return iredis.Redis.Set(redisCtx, s.key(id), value, s.expiration).Err()
}

func (s *redisStore) Get(id string, clear bool) string {
	if iredis.Redis == nil {
		return ""
	}
	val, err := iredis.Redis.Get(redisCtx, s.key(id)).Result()
	if err != nil {
		return ""
	}
	if clear {
		_ = iredis.Redis.Del(redisCtx, s.key(id)).Err()
	}
	return val
}

func (s *redisStore) Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	return s.Get(id, clear) == answer
}
