package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/internal/jwtutil"
)

const CtxUserIDKey = "adminUserID"
const CtxUsernameKey = "adminUsername"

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
		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxUsernameKey, claims.Username)
		c.Next()
	}
}
