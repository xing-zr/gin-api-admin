package service

import (
	"errors"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/cache"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"github.com/xing-zr/gin-api-admin/internal/jwtutil"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AdminUserListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

// AdminUserCreateReq 新建用户（用户名必填）
type AdminUserCreateReq struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Status   int8   `json:"status"`
	DeptID   *uint  `json:"deptId"`
	RoleIDs  []uint `json:"roleIds"`
}

// AdminUserUpdateReq 编辑用户（不允许改用户名，故无 username 字段）
type AdminUserUpdateReq struct {
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Status   int8   `json:"status"`
	DeptID   *uint  `json:"deptId"`
	RoleIDs  []uint `json:"roleIds"`
}

func hashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func AdminUserList(req AdminUserListReq) (list []model.AdminUser, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminUser{}).Preload("Roles")
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("username LIKE ? OR nickname LIKE ?", kw, kw)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	if err == nil {
		fillUserDepts(list)
	}
	return
}

func AdminUserGet(id uint) (*model.AdminUser, error) {
	var u model.AdminUser
	if err := db.DB.Preload("Roles").First(&u, id).Error; err != nil {
		return nil, err
	}
	fillUserDept(&u)
	return &u, nil
}

func AdminUserCreate(req AdminUserCreateReq) error {
	if req.Password == "" {
		return errors.New("密码不能为空")
	}
	var n int64
	db.DB.Model(&model.AdminUser{}).Where("username = ?", req.Username).Count(&n)
	if n > 0 {
		return errors.New("用户名已存在")
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	if req.DeptID != nil {
		var deptN int64
		db.DB.Model(&model.AdminDept{}).Where("id = ?", *req.DeptID).Count(&deptN)
		if deptN == 0 {
			return errors.New("部门不存在")
		}
	}
	u := model.AdminUser{
		Username: req.Username,
		Password: hash,
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
		Status:   req.Status,
		DeptID:   req.DeptID,
	}
	if u.Status == 0 {
		u.Status = 1
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		if len(req.RoleIDs) > 0 {
			var roles []model.AdminRole
			if err := tx.Find(&roles, req.RoleIDs).Error; err != nil {
				return err
			}
			if err := tx.Model(&u).Association("Roles").Replace(roles); err != nil {
				return err
			}
		}
		InvalidateUserPermCache(u.ID)
		return nil
	})
}

func AdminUserUpdate(id uint, req AdminUserUpdateReq) error {
	var u model.AdminUser
	if err := db.DB.First(&u, id).Error; err != nil {
		return err
	}
	updates := map[string]interface{}{
		"nickname": req.Nickname,
		"avatar":   req.Avatar,
		"status":   req.Status,
		"dept_id":  req.DeptID,
	}
	if req.DeptID != nil {
		var deptN int64
		db.DB.Model(&model.AdminDept{}).Where("id = ?", *req.DeptID).Count(&deptN)
		if deptN == 0 {
			return errors.New("部门不存在")
		}
	}
	if req.Password != "" {
		hash, err := hashPassword(req.Password)
		if err != nil {
			return err
		}
		updates["password"] = hash
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&u).Updates(updates).Error; err != nil {
			return err
		}
		var roles []model.AdminRole
		if len(req.RoleIDs) > 0 {
			if err := tx.Find(&roles, req.RoleIDs).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&u).Association("Roles").Replace(roles); err != nil {
			return err
		}
		InvalidateUserPermCache(u.ID)
		cache.InvalidateUserStatus(u.ID)
		if req.Password != "" || req.Status != 1 {
			jwtutil.RevokeAllUserSessions(u.ID)
		}
		return nil
	})
}

func AdminUserDelete(id uint) error {
	if id == 1 {
		return errors.New("内置管理员不可删除")
	}
	var u model.AdminUser
	if err := db.DB.First(&u, id).Error; err != nil {
		return err
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&u).Association("Roles").Clear(); err != nil {
			return err
		}
		if err := tx.Delete(&u).Error; err != nil {
			return err
		}
		InvalidateUserPermCache(u.ID)
		cache.InvalidateUserStatus(u.ID)
		jwtutil.RevokeAllUserSessions(u.ID)
		return nil
	})
}
