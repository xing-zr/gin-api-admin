package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

var sensitiveBodyKeyRe = regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token)`)
var sensitiveJSONStringRe = regexp.MustCompile(`(?i)("(?:password|passwd|pwd|old_password|new_password|secret|token)"\s*:\s*)"(?:\\.|[^"\\])*"`)

const (
	opLogBodyMaxBytes = 8192
	opLogBodyMaxRunes = 4000
	opLogQueueSize    = 2048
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

var (
	opLogCh     chan model.AdminOpLog
	opLogStopCh chan struct{}
	opLogOnce   sync.Once
	opLogWg     sync.WaitGroup
)

// InitOpLogWorker 启动异步操作日志写入协程。
func InitOpLogWorker() {
	opLogOnce.Do(func() {
		opLogCh = make(chan model.AdminOpLog, opLogQueueSize)
		opLogStopCh = make(chan struct{})
		opLogWg.Add(1)
		go func() {
			defer opLogWg.Done()
			for {
				select {
				case row := <-opLogCh:
					if err := db.DB.Create(&row).Error; err != nil {
						log.Printf("[op-log] insert failed: %v", err)
					}
				case <-opLogStopCh:
					for {
						select {
						case row := <-opLogCh:
							if err := db.DB.Create(&row).Error; err != nil {
								log.Printf("[op-log] insert failed: %v", err)
							}
						default:
							return
						}
					}
				}
			}
		}()
	})
}

// ShutdownOpLogWorker 优雅关闭操作日志 worker，尽量写完队列内剩余记录。
func ShutdownOpLogWorker() {
	if opLogStopCh == nil {
		return
	}
	close(opLogStopCh)
	opLogWg.Wait()
}

func enqueueOpLog(row model.AdminOpLog) {
	if opLogCh == nil {
		if err := db.DB.Create(&row).Error; err != nil {
			log.Printf("[op-log] insert failed: %v", err)
		}
		return
	}
	select {
	case opLogCh <- row:
	default:
		log.Printf("[op-log] queue full, drop %s %s", row.Method, row.Path)
	}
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
				bodyStr = truncateRunes(redactSensitiveBody(string(raw)), opLogBodyMaxRunes)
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

		enqueueOpLog(model.AdminOpLog{
			AdminUserID: adminUID,
			Username:    username,
			Method:      method,
			Path:        path,
			IP:          c.ClientIP(),
			UserAgent:   ua,
			RequestBody: bodyStr,
			StatusCode:  status,
			LatencyMs:   latency,
		})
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

func redactSensitiveBody(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}

	var v interface{}
	if err := json.Unmarshal([]byte(body), &v); err == nil {
		redactJSONValue(v)
		b, err := json.Marshal(v)
		if err == nil {
			return string(b)
		}
	}

	return sensitiveJSONStringRe.ReplaceAllString(body, `${1}"***"`)
}

func redactJSONValue(v interface{}) {
	switch x := v.(type) {
	case map[string]interface{}:
		for k, val := range x {
			if sensitiveBodyKeyRe.MatchString(k) {
				x[k] = "***"
				continue
			}
			redactJSONValue(val)
		}
	case []interface{}:
		for _, item := range x {
			redactJSONValue(item)
		}
	}
}
