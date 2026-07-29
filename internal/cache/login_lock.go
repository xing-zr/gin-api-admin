package cache

import (
	"fmt"
	"time"

	"github.com/xing-zr/gin-api-admin/config"
	iredis "github.com/xing-zr/gin-api-admin/internal/redis"
)

const (
	loginFailMax      = 5
	loginFailWindow   = 15 * time.Minute
	loginLockDuration = 30 * time.Minute
)

func loginFailKey(username string) string {
	return config.Conf.Redis.Prefix + "admin:login:fail:" + username
}

func loginLockKey(username string) string {
	return config.Conf.Redis.Prefix + "admin:login:lock:" + username
}

// IsLoginLocked 检查用户名是否处于登录锁定状态。
func IsLoginLocked(username string) (locked bool, remain time.Duration) {
	if iredis.Redis == nil || username == "" {
		return false, 0
	}
	ttl, err := iredis.Redis.TTL(redisCtx, loginLockKey(username)).Result()
	if err != nil || ttl <= 0 {
		return false, 0
	}
	return true, ttl
}

// RecordLoginFailure 记录一次登录失败；达到阈值则锁定账号。
func RecordLoginFailure(username string) {
	if iredis.Redis == nil || username == "" {
		return
	}
	failKey := loginFailKey(username)
	n, err := iredis.Redis.Incr(redisCtx, failKey).Result()
	if err != nil {
		return
	}
	if n == 1 {
		_ = iredis.Redis.Expire(redisCtx, failKey, loginFailWindow).Err()
	}
	if n >= loginFailMax {
		_ = iredis.Redis.Set(redisCtx, loginLockKey(username), "1", loginLockDuration).Err()
		_ = iredis.Redis.Del(redisCtx, failKey).Err()
	}
}

// ClearLoginFailures 登录成功后清除失败计数与锁定。
func ClearLoginFailures(username string) {
	if iredis.Redis == nil || username == "" {
		return
	}
	_ = iredis.Redis.Del(redisCtx, loginFailKey(username), loginLockKey(username)).Err()
}

// LoginLockMessage 返回锁定提示文案。
func LoginLockMessage(remain time.Duration) string {
	minutes := int(remain.Minutes())
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Sprintf("登录失败次数过多，账号已锁定 %d 分钟", minutes)
}
