package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/config"
	"github.com/xing-zr/gin-api-admin/internal/db"
	iredis "github.com/xing-zr/gin-api-admin/internal/redis"
)

const RoleCodeSuperAdmin = "super_admin"

const userPermCacheTTL = 30 * time.Minute

var redisCtx = context.Background()

type UserPermSnapshot struct {
	SuperAdmin bool              `json:"superAdmin"`
	Codes      map[string]struct{} `json:"-"`
	CodeList   []string          `json:"codes"`
	Version    int64             `json:"ver"`
}

func redisKey(parts ...string) string {
	return config.Conf.Redis.Prefix + strings.Join(parts, "")
}

func permUserKey(uid uint) string {
	return redisKey("admin:perm:user:", fmt.Sprintf("%d", uid))
}

func permGlobalVerKey() string {
	return redisKey("admin:perm:ver:global")
}

func GetGlobalPermVersion() int64 {
	if iredis.Redis == nil {
		return 0
	}
	v, err := iredis.Redis.Get(redisCtx, permGlobalVerKey()).Int64()
	if err != nil {
		return 0
	}
	return v
}

func BumpGlobalPermVersion() int64 {
	if iredis.Redis == nil {
		return 0
	}
	v, err := iredis.Redis.Incr(redisCtx, permGlobalVerKey()).Result()
	if err != nil {
		log.Printf("[perm] bump global ver: %v", err)
		return 0
	}
	return v
}

func HasPermission(snap *UserPermSnapshot, code string) bool {
	if snap == nil {
		return false
	}
	if snap.SuperAdmin {
		return true
	}
	_, ok := snap.Codes[code]
	return ok
}

func loadUserPermSnapshotFromDB(userID uint) (*UserPermSnapshot, error) {
	var u model.AdminUser
	if err := db.DB.Preload("Roles.Permissions").First(&u, userID).Error; err != nil {
		return nil, err
	}
	if u.Status != 1 {
		return &UserPermSnapshot{SuperAdmin: false, Codes: map[string]struct{}{}, CodeList: []string{}}, nil
	}
	snap := &UserPermSnapshot{
		SuperAdmin: false,
		Codes:      make(map[string]struct{}),
		Version:    GetGlobalPermVersion(),
	}
	for _, r := range u.Roles {
		if r.Status != 1 {
			continue
		}
		if r.Code == RoleCodeSuperAdmin {
			snap.SuperAdmin = true
			break
		}
		for _, p := range r.Permissions {
			if p.Status != 1 || p.Code == "" {
				continue
			}
			snap.Codes[p.Code] = struct{}{}
		}
	}
	if snap.SuperAdmin {
		var all []model.AdminPermission
		if err := db.DB.Where("status = ?", 1).Find(&all).Error; err != nil {
			return nil, err
		}
		for _, p := range all {
			if p.Code != "" {
				snap.Codes[p.Code] = struct{}{}
			}
		}
	}
	snap.CodeList = codesToSortedList(snap.Codes)
	return snap, nil
}

func codesToSortedList(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for c := range m {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func cacheUserPermSnapshot(uid uint, snap *UserPermSnapshot) {
	if iredis.Redis == nil || snap == nil {
		return
	}
	snap.CodeList = codesToSortedList(snap.Codes)
	b, err := json.Marshal(snap)
	if err != nil {
		return
	}
	if err := iredis.Redis.Set(redisCtx, permUserKey(uid), string(b), userPermCacheTTL).Err(); err != nil {
		log.Printf("[perm] cache user %d: %v", uid, err)
	}
}

func GetUserPermSnapshot(userID uint) (*UserPermSnapshot, error) {
	globalVer := GetGlobalPermVersion()
	if iredis.Redis != nil {
		raw, err := iredis.Redis.Get(redisCtx, permUserKey(userID)).Bytes()
		if err == nil && len(raw) > 0 {
			var snap UserPermSnapshot
			if json.Unmarshal(raw, &snap) == nil {
				snap.Codes = make(map[string]struct{}, len(snap.CodeList))
				for _, c := range snap.CodeList {
					snap.Codes[c] = struct{}{}
				}
				if snap.Version == globalVer {
					return &snap, nil
				}
			}
		}
	}
	snap, err := loadUserPermSnapshotFromDB(userID)
	if err != nil {
		return nil, err
	}
	snap.Version = globalVer
	cacheUserPermSnapshot(userID, snap)
	return snap, nil
}

func InvalidateUserPermCache(userIDs ...uint) {
	if iredis.Redis == nil {
		return
	}
	for _, uid := range userIDs {
		_ = iredis.Redis.Del(redisCtx, permUserKey(uid)).Err()
	}
}

func userIDsByRole(roleID uint) []uint {
	var ids []uint
	db.DB.Model(&model.AdminUserRole{}).Where("admin_role_id = ?", roleID).Pluck("admin_user_id", &ids)
	return ids
}

func InvalidateRolePermCache(roleID uint) {
	BumpGlobalPermVersion()
	uids := userIDsByRole(roleID)
	if len(uids) > 0 {
		InvalidateUserPermCache(uids...)
	}
}

func InvalidateAllPermCache() {
	BumpGlobalPermVersion()
	if iredis.Redis == nil {
		return
	}
	prefix := redisKey("admin:perm:user:")
	iter := iredis.Redis.Scan(redisCtx, 0, prefix+"*", 100).Iterator()
	for iter.Next(redisCtx) {
		_ = iredis.Redis.Del(redisCtx, iter.Val()).Err()
	}
}

func MenuPermCode(m model.AdminMenu) string {
	if m.Permission != nil && m.Permission.Code != "" {
		return m.Permission.Code
	}
	return m.Perms
}

// moduleFromPermCode 从权限标识推导模块，如 system:user:list → system:user
func moduleFromPermCode(code string) string {
	if code == "" {
		return ""
	}
	if i := strings.LastIndex(code, ":"); i > 0 {
		return code[:i]
	}
	return code
}

type PermissionVO struct {
	ID       uint   `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Module   string `json:"module"`
	PermType int8   `json:"permType"`
	Sort     int    `json:"sort"`
}

type PermissionModuleTree struct {
	Module      string         `json:"module"`
	ModuleLabel string         `json:"moduleLabel"`
	Permissions []PermissionVO `json:"permissions"`
}

// resolveModuleLabels 从「菜单页 ↔ 权限 module」推导分组显示名，避免硬编码。
// 规则：menu_type=2 的页面菜单绑定了某条权限，该权限的 module 即分组 key，menu.name 即显示名。
func resolveModuleLabels(perms []model.AdminPermission) map[string]string {
	codeToModule := make(map[string]string, len(perms))
	for _, p := range perms {
		codeToModule[p.Code] = p.Module
	}

	labels := make(map[string]string)
	var menus []model.AdminMenu
	if err := db.DB.Where("menu_type = ?", 2).Order("sort ASC, id ASC").Find(&menus).Error; err != nil {
		return labels
	}
	fillMenuPermissions(menus)
	for _, m := range menus {
		mod := ""
		if m.Permission != nil && m.Permission.Module != "" {
			mod = m.Permission.Module
		} else if code := MenuPermCode(m); code != "" {
			mod = codeToModule[code]
		}
		if mod == "" {
			continue
		}
		if _, exists := labels[mod]; !exists {
			labels[mod] = m.Name
		}
	}
	return labels
}

func fallbackModuleLabel(mod string, perms []PermissionVO) string {
	for _, p := range perms {
		if p.PermType == 1 {
			return p.Name
		}
	}
	return mod
}

func PermissionTree() ([]PermissionModuleTree, error) {
	var list []model.AdminPermission
	if err := db.DB.Where("status = ?", 1).Order("module ASC, sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	byModule := make(map[string][]PermissionVO)
	order := make([]string, 0)
	for _, p := range list {
		if _, ok := byModule[p.Module]; !ok {
			order = append(order, p.Module)
		}
		byModule[p.Module] = append(byModule[p.Module], PermissionVO{
			ID: p.ID, Code: p.Code, Name: p.Name, Module: p.Module, PermType: p.PermType, Sort: p.Sort,
		})
	}
	moduleLabels := resolveModuleLabels(list)
	out := make([]PermissionModuleTree, 0, len(order))
	for _, mod := range order {
		label := moduleLabels[mod]
		if label == "" {
			label = fallbackModuleLabel(mod, byModule[mod])
		}
		out = append(out, PermissionModuleTree{
			Module: mod, ModuleLabel: label, Permissions: byModule[mod],
		})
	}
	return out, nil
}

func PermissionFlat() ([]PermissionVO, error) {
	var list []model.AdminPermission
	if err := db.DB.Where("status = ?", 1).Order("module ASC, sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	out := make([]PermissionVO, 0, len(list))
	for _, p := range list {
		out = append(out, PermissionVO{
			ID: p.ID, Code: p.Code, Name: p.Name, Module: p.Module, PermType: p.PermType, Sort: p.Sort,
		})
	}
	return out, nil
}
