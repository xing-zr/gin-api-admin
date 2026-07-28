// Package captcha 基于 github.com/mojocn/base64Captcha 的图形验证码生成与校验（Redis 存储、默认数字图）。
package captcha

import (
	"sync"
	"time"

	"github.com/mojocn/base64Captcha"
)

const captchaExpiration = 10 * time.Minute

var (
	once   sync.Once
	engine *base64Captcha.Captcha
)

func engineSingleton() *base64Captcha.Captcha {
	once.Do(func() {
		store := newRedisStore(captchaExpiration)
		driver := base64Captcha.NewDriverDigit(48, 140, 4, 0.18, 8)
		engine = base64Captcha.NewCaptcha(driver, store)
	})
	return engine
}

func Generate() (id, imageBase64 string, err error) {
	id, imageBase64, _, err = engineSingleton().Generate()
	return
}

func Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	return engineSingleton().Verify(id, answer, clear)
}
