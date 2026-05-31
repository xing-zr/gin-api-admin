package service

import (
	"errors"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"gorm.io/gorm"
)

type AdminRoleListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

type AdminRoleSaveReq struct {
	Name          string `json:"name" binding:"required,max=64"`
	Code          string `json:"code" binding:"required,max=64"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	PermissionIDs []uint `json:"permissionIds"`
	MenuIDs       []uint `json:"menuIds"` // 兼容旧前端，优先 permissionIds
}

func AdminRoleList(req AdminRoleListReq) (list []model.AdminRole, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminRole{}).Preload("Permissions")
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("name LIKE ? OR code LIKE ?", kw, kw)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return
}

func AdminRoleGet(id uint) (*model.AdminRole, error) {
	var r model.AdminRole
	if err := db.DB.Preload("Permissions").First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func resolvePermissionIDs(req AdminRoleSaveReq) ([]uint, error) {
	if len(req.PermissionIDs) > 0 {
		return req.PermissionIDs, nil
	}
	if len(req.MenuIDs) == 0 {
		return nil, nil
	}
	var menus []model.AdminMenu
	if err := db.DB.Preload("Permission").Find(&menus, req.MenuIDs).Error; err != nil {
		return nil, err
	}
	idSet := make(map[uint]struct{})
	for _, m := range menus {
		if m.PermissionID != nil && *m.PermissionID > 0 {
			idSet[*m.PermissionID] = struct{}{}
		}
		if m.Perms != "" {
			var p model.AdminPermission
			if err := db.DB.Where("code = ?", m.Perms).First(&p).Error; err == nil {
				idSet[p.ID] = struct{}{}
			}
		}
	}
	ids := make([]uint, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	return ids, nil
}

func AdminRoleCreate(req AdminRoleSaveReq) error {
	var n int64
	db.DB.Model(&model.AdminRole{}).Where("code = ?", req.Code).Count(&n)
	if n > 0 {
		return errors.New("角色编码已存在")
	}
	r := model.AdminRole{Name: req.Name, Code: req.Code, Remark: req.Remark, Status: req.Status}
	if r.Status == 0 {
		r.Status = 1
	}
	permIDs, err := resolvePermissionIDs(req)
	if err != nil {
		return err
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
		if len(permIDs) == 0 {
			return nil
		}
		var perms []model.AdminPermission
		if err := tx.Find(&perms, permIDs).Error; err != nil {
			return err
		}
		if err := tx.Model(&r).Association("Permissions").Replace(perms); err != nil {
			return err
		}
		InvalidateRolePermCache(r.ID)
		return nil
	})
}

func AdminRoleUpdate(id uint, req AdminRoleSaveReq) error {
	var r model.AdminRole
	if err := db.DB.First(&r, id).Error; err != nil {
		return err
	}
	var n int64
	db.DB.Model(&model.AdminRole{}).Where("code = ? AND id <> ?", req.Code, id).Count(&n)
	if n > 0 {
		return errors.New("角色编码已存在")
	}
	permIDs, err := resolvePermissionIDs(req)
	if err != nil {
		return err
	}
	if r.Code == RoleCodeSuperAdmin {
		var allPerms []model.AdminPermission
		if err := db.DB.Where("status = ?", 1).Find(&allPerms).Error; err != nil {
			return err
		}
		permIDs = make([]uint, len(allPerms))
		for i, p := range allPerms {
			permIDs[i] = p.ID
		}
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&r).Updates(map[string]interface{}{
			"name": req.Name, "code": req.Code, "remark": req.Remark, "status": req.Status,
		}).Error; err != nil {
			return err
		}
		var perms []model.AdminPermission
		if len(permIDs) > 0 {
			if err := tx.Find(&perms, permIDs).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&r).Association("Permissions").Replace(perms); err != nil {
			return err
		}
		InvalidateRolePermCache(r.ID)
		return nil
	})
}

func AdminRoleDelete(id uint) error {
	var r model.AdminRole
	if err := db.DB.First(&r, id).Error; err != nil {
		return err
	}
	if r.Code == RoleCodeSuperAdmin {
		return errors.New("内置角色 super_admin 不可删除")
	}
	roleID := r.ID
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&r).Association("Permissions").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&r).Association("Menus").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&r).Association("Users").Clear(); err != nil {
			return err
		}
		if err := tx.Delete(&r).Error; err != nil {
			return err
		}
		InvalidateRolePermCache(roleID)
		return nil
	})
}

func AdminRoleAll() ([]model.AdminRole, error) {
	var list []model.AdminRole
	err := db.DB.Where("status = ?", 1).Order("id ASC").Find(&list).Error
	return list, err
}
