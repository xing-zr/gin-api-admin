package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/config"
	"github.com/xing-zr/gin-api-admin/internal/db"
	iredis "github.com/xing-zr/gin-api-admin/internal/redis"
)

const userStatusCacheTTL = 10 * time.Minute

var redisCtx = context.Background()

func userStatusKey(uid uint) string {
	return config.Conf.Redis.Prefix + "admin:user:status:" + fmt.Sprintf("%d", uid)
}

// GetUserStatus 优先读 Redis，未命中再查库并回填。
func GetUserStatus(uid uint) (status int8, ok bool, err error) {
	if iredis.Redis != nil {
		v, err := iredis.Redis.Get(redisCtx, userStatusKey(uid)).Result()
		if err == nil {
			n, convErr := strconv.ParseInt(v, 10, 8)
			if convErr == nil {
				return int8(n), true, nil
			}
		}
	}

	var u model.AdminUser
	if err := db.DB.Select("id", "status").First(&u, uid).Error; err != nil {
		return 0, false, err
	}
	_ = SetUserStatus(uid, u.Status)
	return u.Status, true, nil
}

func SetUserStatus(uid uint, status int8) error {
	if iredis.Redis == nil {
		return nil
	}
	return iredis.Redis.Set(redisCtx, userStatusKey(uid), strconv.Itoa(int(status)), userStatusCacheTTL).Err()
}

func InvalidateUserStatus(uid uint) {
	if iredis.Redis == nil {
		return
	}
	_ = iredis.Redis.Del(redisCtx, userStatusKey(uid)).Err()
}
