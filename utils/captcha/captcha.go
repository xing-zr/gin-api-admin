// Package captcha 基于 github.com/mojocn/base64Captcha 的图形验证码生成与校验（内存存储、默认数字图）。
package captcha

import (
	"sync"
	"time"

	"github.com/mojocn/base64Captcha"
)

var (
	once   sync.Once
	engine *base64Captcha.Captcha
)

func engineSingleton() *base64Captcha.Captcha {
	once.Do(func() {
		store := base64Captcha.NewMemoryStore(10240, 10*time.Minute)
		// NewDriverDigit(高, 宽, 位数, MaxSkew, DotCount)
		// MaxSkew 越小数字越正、越少扭曲；DotCount 为背景圆点数量，越少干扰越小
		driver := base64Captcha.NewDriverDigit(48, 140, 4, 0.18, 8)
		engine = base64Captcha.NewCaptcha(driver, store)
	})
	return engine
}

// Generate 生成验证码，返回 id 与 base64 图片数据（含 data:image/png;base64, 前缀，可直接作为 img src）。
func Generate() (id, imageBase64 string, err error) {
	id, imageBase64, _, err = engineSingleton().Generate()
	return
}

// Verify 校验用户输入是否与 id 对应；clear 为 true 时验证成功后从存储中删除（防重复使用）。
func Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	return engineSingleton().Verify(id, answer, clear)
}
