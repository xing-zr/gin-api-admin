package service

import (
	"strings"
	"sync"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type apiRouteEntry struct {
	Method   string
	Pattern  string
	PermCode string
}

var (
	apiRoutesMu sync.RWMutex
	apiRoutes   []apiRouteEntry
)

func InitAPIRoutes() error {
	return ReloadAPIRoutes()
}

func ReloadAPIRoutes() error {
	var rows []model.AdminAPI
	if err := db.DB.Where("status = ?", 1).Find(&rows).Error; err != nil {
		return err
	}
	fillAPIPermissions(rows)
	list := make([]apiRouteEntry, 0, len(rows))
	for _, r := range rows {
		code := r.Permission.Code
		if code == "" {
			continue
		}
		list = append(list, apiRouteEntry{
			Method: strings.ToUpper(r.Method), Pattern: r.PathPattern, PermCode: code,
		})
	}
	apiRoutesMu.Lock()
	apiRoutes = list
	apiRoutesMu.Unlock()
	BumpGlobalPermVersion()
	return nil
}

func matchPathPattern(pattern, path string) bool {
	pp := strings.Split(strings.Trim(pattern, "/"), "/")
	ap := strings.Split(strings.Trim(path, "/"), "/")
	if len(pp) != len(ap) {
		return false
	}
	for i := range pp {
		if strings.HasPrefix(pp[i], ":") {
			continue
		}
		if pp[i] != ap[i] {
			return false
		}
	}
	return true
}

// MatchAPIRoute 匹配请求对应的权限 code；ok=false 表示未注册需拒绝
func MatchAPIRoute(method, path string) (permCode string, ok bool) {
	method = strings.ToUpper(method)
	apiRoutesMu.RLock()
	defer apiRoutesMu.RUnlock()
	for _, r := range apiRoutes {
		if r.Method == method && matchPathPattern(r.Pattern, path) {
			return r.PermCode, true
		}
	}
	return "", false
}
