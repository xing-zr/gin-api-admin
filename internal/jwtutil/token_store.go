package jwtutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xing-zr/gin-api-admin/config"
	iredis "github.com/xing-zr/gin-api-admin/internal/redis"
)

var redisCtx = context.Background()

func redisKey(parts ...string) string {
	return config.Conf.Redis.Prefix + strings.Join(parts, "")
}

func blacklistKey(jti string) string {
	return redisKey("jwt:blacklist:", jti)
}

func refreshTokenKey(token string) string {
	return redisKey("jwt:refresh:token:", token)
}

func refreshUserKey(userID uint) string {
	return redisKey("jwt:refresh:user:", fmt.Sprintf("%d", userID))
}

func revokedAfterKey(userID uint) string {
	return redisKey("jwt:revoked_after:", fmt.Sprintf("%d", userID))
}

func sessionRevokeTTL() time.Duration {
	h := config.Conf.JWT.ExpireHours
	if h <= 0 {
		h = 72
	}
	rh := config.Conf.JWT.RefreshExpireHours
	if rh <= 0 {
		rh = 168
	}
	if rh > h {
		h = rh
	}
	return time.Duration(h) * time.Hour
}

func refreshExpireDuration() time.Duration {
	h := config.Conf.JWT.RefreshExpireHours
	if h <= 0 {
		h = 168
	}
	return time.Duration(h) * time.Hour
}

func NewRandomToken(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func BlacklistJTI(jti string, exp time.Time) error {
	if iredis.Redis == nil || jti == "" {
		return nil
	}
	ttl := time.Until(exp)
	if ttl <= 0 {
		ttl = time.Minute
	}
	return iredis.Redis.Set(redisCtx, blacklistKey(jti), "1", ttl).Err()
}

func IsBlacklisted(jti string) (bool, error) {
	if iredis.Redis == nil || jti == "" {
		return false, nil
	}
	n, err := iredis.Redis.Exists(redisCtx, blacklistKey(jti)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func SaveRefreshToken(token string, userID uint, username string) error {
	if iredis.Redis == nil {
		return nil
	}
	RevokeUserRefreshTokens(userID)
	ttl := refreshExpireDuration()
	pipe := iredis.Redis.TxPipeline()
	pipe.Set(redisCtx, refreshTokenKey(token), fmt.Sprintf("%d:%s", userID, username), ttl)
	pipe.Set(redisCtx, refreshUserKey(userID), token, ttl)
	_, err := pipe.Exec(redisCtx)
	return err
}

func GetRefreshToken(token string) (userID uint, username string, ok bool, err error) {
	if iredis.Redis == nil || token == "" {
		return 0, "", false, nil
	}
	val, err := iredis.Redis.Get(redisCtx, refreshTokenKey(token)).Result()
	if err != nil {
		return 0, "", false, nil
	}
	parts := strings.SplitN(val, ":", 2)
	if len(parts) != 2 {
		return 0, "", false, nil
	}
	uid64, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, "", false, nil
	}
	return uint(uid64), parts[1], true, nil
}

func DeleteRefreshToken(token string) {
	if iredis.Redis == nil || token == "" {
		return
	}
	val, err := iredis.Redis.Get(redisCtx, refreshTokenKey(token)).Result()
	if err == nil {
		if parts := strings.SplitN(val, ":", 2); len(parts) == 2 {
			if uid64, parseErr := strconv.ParseUint(parts[0], 10, 64); parseErr == nil {
				cur, _ := iredis.Redis.Get(redisCtx, refreshUserKey(uint(uid64))).Result()
				if cur == token {
					_ = iredis.Redis.Del(redisCtx, refreshUserKey(uint(uid64))).Err()
				}
			}
		}
	}
	_ = iredis.Redis.Del(redisCtx, refreshTokenKey(token)).Err()
}

func RevokeUserRefreshTokens(userID uint) {
	if iredis.Redis == nil {
		return
	}
	token, err := iredis.Redis.Get(redisCtx, refreshUserKey(userID)).Result()
	if err == nil && token != "" {
		_ = iredis.Redis.Del(redisCtx, refreshTokenKey(token)).Err()
	}
	_ = iredis.Redis.Del(redisCtx, refreshUserKey(userID)).Err()
}

// SetUserRevokedAfter 使该时间点之前签发的 access token 全部失效。
func SetUserRevokedAfter(userID uint) error {
	if iredis.Redis == nil {
		return nil
	}
	now := time.Now().Unix()
	return iredis.Redis.Set(redisCtx, revokedAfterKey(userID), strconv.FormatInt(now, 10), sessionRevokeTTL()).Err()
}

// IsUserTokenRevoked 判断 access token 是否在用户会话撤销时间之前签发。
func IsUserTokenRevoked(userID uint, issuedAt time.Time) (bool, error) {
	if iredis.Redis == nil || userID == 0 || issuedAt.IsZero() {
		return false, nil
	}
	val, err := iredis.Redis.Get(redisCtx, revokedAfterKey(userID)).Result()
	if err != nil {
		return false, nil
	}
	revokedAt, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return false, nil
	}
	return issuedAt.Unix() <= revokedAt, nil
}

// RevokeAllUserSessions 撤销用户全部 refresh token，并使现有 access token 失效。
func RevokeAllUserSessions(userID uint) {
	RevokeUserRefreshTokens(userID)
	_ = SetUserRevokedAfter(userID)
}
