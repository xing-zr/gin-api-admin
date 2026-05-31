package middleware

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

const (
	opLogBodyMaxBytes = 8192
	opLogBodyMaxRunes = 4000
)

type opLogResponseWriter struct {
	gin.ResponseWriter
	status int
}

func (w *opLogResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *opLogResponseWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}

// AdminOpLog 记录 /api/admin 下除 GET、HEAD、OPTIONS 外的请求（需在 JWTAuth 之后注册）
func AdminOpLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := strings.ToUpper(c.Request.Method)
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}

		var adminUID uint
		var username string
		if uidVal, ok := c.Get(CtxUserIDKey); ok {
			if u, ok := uidVal.(uint); ok {
				adminUID = u
			}
		}
		if nameVal, ok := c.Get(CtxUsernameKey); ok {
			if s, ok := nameVal.(string); ok {
				username = s
			}
		}

		var bodyStr string
		if c.Request.Body != nil {
			raw, err := io.ReadAll(io.LimitReader(c.Request.Body, opLogBodyMaxBytes))
			if err == nil {
				c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
				bodyStr = truncateRunes(string(raw), opLogBodyMaxRunes)
			}
		}

		path := c.Request.URL.Path
		blw := &opLogResponseWriter{ResponseWriter: c.Writer, status: 0}
		c.Writer = blw

		start := time.Now()
		c.Next()
		latency := time.Since(start).Milliseconds()

		status := blw.status
		if status == 0 {
			status = 200
		}

		ua := c.Request.UserAgent()
		if len(ua) > 2000 {
			ua = ua[:2000]
		}

		logRow := model.AdminOpLog{
			AdminUserID: adminUID,
			Username:    username,
			Method:      method,
			Path:        path,
			IP:          c.ClientIP(),
			UserAgent:   ua,
			RequestBody: bodyStr,
			StatusCode:  status,
			LatencyMs:   latency,
		}
		if err := db.DB.Create(&logRow).Error; err != nil {
			log.Printf("[op-log] insert failed: %v", err)
		}
	}
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "…(truncated)"
}
