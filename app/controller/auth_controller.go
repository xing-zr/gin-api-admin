package controller

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/middleware"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
	"github.com/xing-zr/gin-api-admin/internal/jwtutil"
	"github.com/xing-zr/gin-api-admin/utils/captcha"
)

type AuthController struct{}

func NewAuthController() *AuthController {
	return &AuthController{}
}

// Captcha GET /api/auth/captcha 获取图形验证码（无需登录）
func (a *AuthController) Captcha(c *gin.Context) {
	id, b64s, err := captcha.Generate()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"captchaId": id, "imageBase64": b64s})
}

func (a *AuthController) Login(c *gin.Context) {
	var req service.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	out, err := service.Login(req, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		response.FailUnauthorized(c, err.Error())
		return
	}
	response.OK(c, out)
}

func (a *AuthController) Refresh(c *gin.Context) {
	var req service.RefreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	out, err := service.Refresh(req)
	if err != nil {
		response.FailUnauthorized(c, err.Error())
		return
	}
	response.OK(c, out)
}

func (a *AuthController) Logout(c *gin.Context) {
	var req service.LogoutReq
	_ = c.ShouldBindJSON(&req)

	jti := ""
	if v, ok := c.Get(middleware.CtxJTIKey); ok {
		jti, _ = v.(string)
	}
	raw := bearerToken(c.GetHeader("Authorization"))
	var exp time.Time
	if raw != "" {
		if claims, err := jwtutil.Parse(raw); err == nil {
			exp = jwtutil.ClaimsExpiry(claims)
			if jti == "" {
				jti = claims.JTI
			}
		}
	}
	_ = service.Logout(raw, req.RefreshToken, jti, exp)
	response.OK(c, nil)
}

func bearerToken(h string) string {
	const p = "Bearer "
	if !strings.HasPrefix(h, p) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, p))
}

func (a *AuthController) ChangePassword(c *gin.Context) {
	uid, ok := c.Get(middleware.CtxUserIDKey)
	if !ok {
		response.FailUnauthorized(c, "未登录")
		return
	}
	var req service.ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.ChangePassword(uid.(uint), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (a *AuthController) Profile(c *gin.Context) {
	uid, ok := c.Get(middleware.CtxUserIDKey)
	if !ok {
		response.FailUnauthorized(c, "未登录")
		return
	}
	out, err := service.Profile(uid.(uint))
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, out)
}
