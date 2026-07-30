package service

import (
	"errors"
	"sort"
	"time"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/cache"
	"github.com/xing-zr/gin-api-admin/utils/captcha"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"github.com/xing-zr/gin-api-admin/internal/jwtutil"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	CaptchaId   string `json:"captchaId" binding:"required"`
	CaptchaCode string `json:"captchaCode" binding:"required"`
}

type LoginResp struct {
	Token        string      `json:"token"`
	RefreshToken string      `json:"refreshToken,omitempty"`
	User         AdminUserVO `json:"user"`
	Menus        []MenuTree  `json:"menus"`
	Permissions  []string    `json:"permissions"`
	SuperAdmin   bool        `json:"superAdmin"`
}

type AdminUserVO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Status   int8   `json:"status"`
}

type MenuTree struct {
	ID        uint       `json:"id"`
	ParentID  uint       `json:"parentId"`
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Component string     `json:"component"`
	Redirect  string     `json:"redirect"`
	Icon      string     `json:"icon"`
	Sort      int        `json:"sort"`
	Hidden    bool       `json:"hidden"`
	Perms     string     `json:"perms"`
	MenuType  int8       `json:"menuType"`
	Children  []MenuTree `json:"children,omitempty"`
}

func Login(req LoginReq, ip, userAgent string) (*LoginResp, error) {
	if !captcha.Verify(req.CaptchaId, req.CaptchaCode, true) {
		RecordLoginLog(0, req.Username, ip, userAgent, 0, "验证码错误")
		return nil, errors.New("验证码错误或已过期")
	}
	if locked, remain := cache.IsLoginLocked(req.Username); locked {
		msg := cache.LoginLockMessage(remain)
		RecordLoginLog(0, req.Username, ip, userAgent, 0, msg)
		return nil, errors.New(msg)
	}
	var u model.AdminUser
	err := db.DB.Where("username = ?", req.Username).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cache.RecordLoginFailure(req.Username)
			RecordLoginLog(0, req.Username, ip, userAgent, 0, "用户名或密码错误")
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}
	if u.Status != 1 {
		RecordLoginLog(u.ID, u.Username, ip, userAgent, 0, "账号已禁用")
		return nil, errors.New("账号已禁用")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		cache.RecordLoginFailure(req.Username)
		RecordLoginLog(u.ID, u.Username, ip, userAgent, 0, "用户名或密码错误")
		return nil, errors.New("用户名或密码错误")
	}
	cache.ClearLoginFailures(req.Username)
	token, _, _, err := jwtutil.Sign(u.ID, u.Username)
	if err != nil {
		RecordLoginLog(u.ID, u.Username, ip, userAgent, 0, "签发token失败")
		return nil, err
	}
	refreshToken, err := jwtutil.NewRandomToken(32)
	if err != nil {
		RecordLoginLog(u.ID, u.Username, ip, userAgent, 0, "签发refresh token失败")
		return nil, err
	}
	if err := jwtutil.SaveRefreshToken(refreshToken, u.ID, u.Username); err != nil {
		RecordLoginLog(u.ID, u.Username, ip, userAgent, 0, "保存refresh token失败")
		return nil, err
	}
	RecordLoginLog(u.ID, u.Username, ip, userAgent, 1, "")
	resp, err := buildLoginResp(u.ID, token, refreshToken)
	return resp, err
}

type RefreshReq struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type LogoutReq struct {
	RefreshToken string `json:"refreshToken"`
}

func Refresh(req RefreshReq) (*LoginResp, error) {
	userID, username, ok, err := jwtutil.GetRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("refresh token 无效或已过期")
	}
	status, found, err := cache.GetUserStatus(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	if !found || status != 1 {
		jwtutil.DeleteRefreshToken(req.RefreshToken)
		return nil, errors.New("账号已禁用")
	}

	token, _, _, err := jwtutil.Sign(userID, username)
	if err != nil {
		return nil, err
	}
	jwtutil.DeleteRefreshToken(req.RefreshToken)
	newRefresh, err := jwtutil.NewRandomToken(32)
	if err != nil {
		return nil, err
	}
	if err := jwtutil.SaveRefreshToken(newRefresh, userID, username); err != nil {
		return nil, err
	}
	return buildLoginResp(userID, token, newRefresh)
}

func Logout(accessToken, refreshToken string, jti string, exp time.Time) error {
	if jti != "" {
		_ = jwtutil.BlacklistJTI(jti, exp)
	} else if accessToken != "" {
		if claims, err := jwtutil.Parse(accessToken); err == nil && claims.JTI != "" {
			_ = jwtutil.BlacklistJTI(claims.JTI, jwtutil.ClaimsExpiry(claims))
		}
	}
	if refreshToken != "" {
		jwtutil.DeleteRefreshToken(refreshToken)
	}
	return nil
}

func Profile(userID uint) (*LoginResp, error) {
	return buildLoginResp(userID, "", "")
}

type ChangePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

func ChangePassword(userID uint, req ChangePasswordReq) error {
	if len(req.NewPassword) < 6 {
		return errors.New("新密码至少 6 位")
	}
	if req.OldPassword == req.NewPassword {
		return errors.New("新密码不能与原密码相同")
	}
	var u model.AdminUser
	if err := db.DB.First(&u, userID).Error; err != nil {
		return errors.New("用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("原密码错误")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := db.DB.Model(&u).Update("password", string(hash)).Error; err != nil {
		return err
	}
	cache.InvalidateUserStatus(userID)
	jwtutil.RevokeAllUserSessions(userID)
	return nil
}

func buildLoginResp(userID uint, token, refreshToken string) (*LoginResp, error) {
	var u model.AdminUser
	if err := db.DB.First(&u, userID).Error; err != nil {
		return nil, err
	}
	snap, err := GetUserPermSnapshot(userID)
	if err != nil {
		return nil, err
	}
	menus, err := menusForSnapshot(snap)
	if err != nil {
		return nil, err
	}
	tree := BuildMenuTree(menus)
	return &LoginResp{
		Token:        token,
		RefreshToken: refreshToken,
		User: AdminUserVO{
			ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Status: u.Status,
		},
		Menus:       tree,
		Permissions: snap.CodeList,
		SuperAdmin:  snap.SuperAdmin,
	}, nil
}

func menusForSnapshot(snap *UserPermSnapshot) ([]model.AdminMenu, error) {
	var all []model.AdminMenu
	if err := db.DB.Order("sort ASC, id ASC").Find(&all).Error; err != nil {
		return nil, err
	}
	fillMenuPermissions(all)
	if snap.SuperAdmin {
		return filterNavMenus(all), nil
	}
	visible := make(map[uint]bool)
	for _, m := range all {
		if m.MenuType == 3 {
			continue
		}
		code := MenuPermCode(m)
		if code != "" && HasPermission(snap, code) {
			visible[m.ID] = true
		}
	}
	for _, m := range all {
		if m.MenuType == 3 && m.ParentID > 0 {
			code := MenuPermCode(m)
			if code != "" && HasPermission(snap, code) {
				visible[m.ParentID] = true
			}
		}
	}
	for {
		changed := false
		for _, m := range all {
			if m.MenuType != 1 || visible[m.ID] {
				continue
			}
			for _, child := range all {
				if child.ParentID == m.ID && visible[child.ID] {
					visible[m.ID] = true
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}
	out := make([]model.AdminMenu, 0, len(all))
	for _, m := range all {
		if visible[m.ID] && m.MenuType != 3 {
			out = append(out, m)
		}
	}
	return out, nil
}

func filterNavMenus(all []model.AdminMenu) []model.AdminMenu {
	out := make([]model.AdminMenu, 0, len(all))
	for _, m := range all {
		if m.MenuType != 3 {
			out = append(out, m)
		}
	}
	return out
}

func BuildMenuTree(flat []model.AdminMenu) []MenuTree {
	byParent := make(map[uint][]model.AdminMenu)
	for _, m := range flat {
		pid := m.ParentID
		byParent[pid] = append(byParent[pid], m)
	}
	var build func(pid uint) []MenuTree
	build = func(pid uint) []MenuTree {
		list := byParent[pid]
		sort.Slice(list, func(i, j int) bool {
			if list[i].Sort == list[j].Sort {
				return list[i].ID < list[j].ID
			}
			return list[i].Sort < list[j].Sort
		})
		out := make([]MenuTree, 0, len(list))
		for _, m := range list {
			perms := MenuPermCode(m)
			node := MenuTree{
				ID: m.ID, ParentID: m.ParentID, Name: m.Name, Path: m.Path, Component: m.Component,
				Redirect: m.Redirect, Icon: m.Icon, Sort: m.Sort, Hidden: m.Hidden, Perms: perms, MenuType: m.MenuType,
				Children: build(m.ID),
			}
			out = append(out, node)
		}
		return out
	}
	return build(0)
}
