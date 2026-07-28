package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
)

type rateVisitor struct {
	count   int
	resetAt time.Time
}

// RateLimit 按客户端 IP 做固定窗口限流。maxRequests 为窗口内允许次数，window 为窗口长度。
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	if maxRequests <= 0 {
		maxRequests = 10
	}
	if window <= 0 {
		window = time.Minute
	}

	var mu sync.Mutex
	visitors := make(map[string]*rateVisitor)

	go func() {
		ticker := time.NewTicker(window)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			mu.Lock()
			for ip, v := range visitors {
				if now.After(v.resetAt) {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		v, ok := visitors[ip]
		if !ok || now.After(v.resetAt) {
			visitors[ip] = &rateVisitor{count: 1, resetAt: now.Add(window)}
			mu.Unlock()
			c.Next()
			return
		}
		if v.count >= maxRequests {
			mu.Unlock()
			response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		v.count++
		mu.Unlock()
		c.Next()
	}
}
