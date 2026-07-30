package service

import (
	"errors"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type AdminPermissionListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
	Module   string `form:"module"`
}

type AdminPermissionSaveReq struct {
	Code     string `json:"code" binding:"required,max=128"`
	Name     string `json:"name" binding:"required,max=64"`
	MenuID   uint   `json:"menuId"`
	Module   string `json:"module" binding:"max=64"`
	PermType int8   `json:"permType"`
	Status   int8   `json:"status"`
	Sort     int    `json:"sort"`
	Remark   string `json:"remark"`
}

func resolvePermissionModule(menuID uint, module string) (string, error) {
	if menuID > 0 {
		var m model.AdminMenu
		if err := db.DB.First(&m, menuID).Error; err != nil {
			return "", errors.New("所选菜单不存在")
		}
		fillMenuPermission(&m)
		if m.MenuType != 2 {
			return "", errors.New("请选择页面类型的菜单")
		}
		code := MenuPermCode(m)
		if code == "" {
			return "", errors.New("所选菜单未绑定权限标识")
		}
		mod := moduleFromPermCode(code)
		if mod == "" {
			return "", errors.New("无法从菜单权限推导模块")
		}
		return mod, nil
	}
	if module == "" {
		return "", errors.New("请选择所属菜单")
	}
	return module, nil
}

func AdminPermissionList(req AdminPermissionListReq) (list []model.AdminPermission, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminPermission{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("code LIKE ? OR name LIKE ? OR module LIKE ?", kw, kw, kw)
	}
	if req.Module != "" {
		q = q.Where("module = ?", req.Module)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("module ASC, sort ASC, id ASC").
		Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return
}

func AdminPermissionGet(id uint) (*model.AdminPermission, error) {
	var p model.AdminPermission
	if err := db.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func AdminPermissionCreate(req AdminPermissionSaveReq) error {
	var n int64
	db.DB.Model(&model.AdminPermission{}).Where("code = ?", req.Code).Count(&n)
	if n > 0 {
		return errors.New("权限标识已存在")
	}
	if req.PermType == 0 {
		req.PermType = 1
	}
	if req.Status == 0 {
		req.Status = 1
	}
	mod, err := resolvePermissionModule(req.MenuID, req.Module)
	if err != nil {
		return err
	}
	p := model.AdminPermission{
		Code: req.Code, Name: req.Name, Module: mod,
		PermType: req.PermType, Status: req.Status, Sort: req.Sort, Remark: req.Remark,
	}
	if err := db.DB.Create(&p).Error; err != nil {
		return err
	}
	InvalidateAllPermCache()
	return nil
}

func AdminPermissionUpdate(id uint, req AdminPermissionSaveReq) error {
	var p model.AdminPermission
	if err := db.DB.First(&p, id).Error; err != nil {
		return err
	}
	var n int64
	db.DB.Model(&model.AdminPermission{}).Where("code = ? AND id <> ?", req.Code, id).Count(&n)
	if n > 0 {
		return errors.New("权限标识已存在")
	}
	if req.PermType == 0 {
		req.PermType = 1
	}
	mod, err := resolvePermissionModule(req.MenuID, req.Module)
	if err != nil {
		return err
	}
	err = db.DB.Model(&p).Updates(map[string]interface{}{
		"code": req.Code, "name": req.Name, "module": mod,
		"perm_type": req.PermType, "status": req.Status, "sort": req.Sort, "remark": req.Remark,
	}).Error
	if err != nil {
		return err
	}
	InvalidateAllPermCache()
	return nil
}

func AdminPermissionDelete(id uint) error {
	var p model.AdminPermission
	if err := db.DB.First(&p, id).Error; err != nil {
		return err
	}
	var apiN int64
	db.DB.Model(&model.AdminAPI{}).Where("permission_id = ?", id).Count(&apiN)
	if apiN > 0 {
		return errors.New("仍有接口引用该权限，请先解除接口绑定")
	}
	var roleN int64
	db.DB.Model(&model.AdminRolePermission{}).Where("admin_permission_id = ?", id).Count(&roleN)
	if roleN > 0 {
		return errors.New("仍有角色使用该权限，请先从角色中移除")
	}
	if err := db.DB.Delete(&p).Error; err != nil {
		return err
	}
	InvalidateAllPermCache()
	return nil
}

func AdminPermissionAll() ([]model.AdminPermission, error) {
	var list []model.AdminPermission
	err := db.DB.Where("status = ?", 1).Order("module ASC, sort ASC, id ASC").Find(&list).Error
	return list, err
}
