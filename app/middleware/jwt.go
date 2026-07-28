package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/internal/jwtutil"
)

const CtxUserIDKey = "adminUserID"
const CtxUsernameKey = "adminUsername"
const CtxJTIKey = "adminJTI"

// JWTAuth 校验 Authorization: Bearer <token>
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" {
			response.FailUnauthorized(c, "未登录或 token 缺失")
			c.Abort()
			return
		}
		const p = "Bearer "
		if !strings.HasPrefix(h, p) {
			response.FailUnauthorized(c, "token 格式错误")
			c.Abort()
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(h, p))
		claims, err := jwtutil.Parse(raw)
		if err != nil {
			response.FailUnauthorized(c, "token 无效或已过期")
			c.Abort()
			return
		}
		if claims.JTI != "" {
			blacklisted, err := jwtutil.IsBlacklisted(claims.JTI)
			if err != nil {
				response.FailServer(c, "token 校验失败")
				c.Abort()
				return
			}
			if blacklisted {
				response.FailUnauthorized(c, "token 已失效")
				c.Abort()
				return
			}
		}
		issuedAt := jwtutil.ClaimsIssuedAt(claims)
		if revoked, err := jwtutil.IsUserTokenRevoked(claims.UserID, issuedAt); err != nil {
			response.FailServer(c, "token 校验失败")
			c.Abort()
			return
		} else if revoked {
			response.FailUnauthorized(c, "token 已失效")
			c.Abort()
			return
		}
		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxUsernameKey, claims.Username)
		c.Set(CtxJTIKey, claims.JTI)
		c.Next()
	}
}
