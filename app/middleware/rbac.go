package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

// ActiveUser 校验账号启用状态（需在 JWTAuth 之后）
func ActiveUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		uidVal, ok := c.Get(CtxUserIDKey)
		if !ok {
			response.FailUnauthorized(c, "未登录")
			c.Abort()
			return
		}
		uid, ok := uidVal.(uint)
		if !ok {
			response.FailUnauthorized(c, "未登录")
			c.Abort()
			return
		}
		var u model.AdminUser
		if err := db.DB.Select("id", "status").First(&u, uid).Error; err != nil {
			response.FailUnauthorized(c, "用户不存在")
			c.Abort()
			return
		}
		if u.Status != 1 {
			response.FailUnauthorized(c, "账号已禁用")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RBAC 接口级权限校验（需在 JWTAuth、ActiveUser 之后）
func RBAC() gin.HandlerFunc {
	return func(c *gin.Context) {
		uidVal, ok := c.Get(CtxUserIDKey)
		if !ok {
			response.FailUnauthorized(c, "未登录")
			c.Abort()
			return
		}
		uid, ok := uidVal.(uint)
		if !ok {
			response.FailUnauthorized(c, "未登录")
			c.Abort()
			return
		}

		permCode, registered := service.MatchAPIRoute(c.Request.Method, c.Request.URL.Path)
		if !registered {
			response.FailForbidden(c, "接口未注册权限")
			c.Abort()
			return
		}

		snap, err := service.GetUserPermSnapshot(uid)
		if err != nil {
			response.FailServer(c, "权限加载失败")
			c.Abort()
			return
		}
		if service.HasPermission(snap, permCode) {
			c.Next()
			return
		}
		response.FailForbidden(c, "无权限: "+permCode)
		c.Abort()
	}
}
