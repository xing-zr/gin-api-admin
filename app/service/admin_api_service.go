package service

import (
	"errors"
	"strings"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type AdminAPIListReq struct {
	Page         int    `form:"page"`
	PageSize     int    `form:"pageSize"`
	Keyword      string `form:"keyword"`
	Method       string `form:"method"`
	PermissionID uint   `form:"permissionId"`
}

type AdminAPISaveReq struct {
	Method       string `json:"method" binding:"required,max=16"`
	PathPattern  string `json:"pathPattern" binding:"required,max=255"`
	PermissionID uint   `json:"permissionId" binding:"required"`
	Name         string `json:"name" binding:"required,max=64"`
	Status       int8   `json:"status"`
}

func AdminAPIList(req AdminAPIListReq) (list []model.AdminAPI, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminAPI{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("path_pattern LIKE ? OR name LIKE ?", kw, kw)
	}
	if req.Method != "" {
		q = q.Where("method = ?", strings.ToUpper(req.Method))
	}
	if req.PermissionID > 0 {
		q = q.Where("permission_id = ?", req.PermissionID)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	if err == nil {
		fillAPIPermissions(list)
	}
	return
}

func AdminAPIGet(id uint) (*model.AdminAPI, error) {
	var row model.AdminAPI
	if err := db.DB.First(&row, id).Error; err != nil {
		return nil, err
	}
	fillAPIPermission(&row)
	return &row, nil
}

func AdminAPICreate(req AdminAPISaveReq) error {
	req.Method = strings.ToUpper(strings.TrimSpace(req.Method))
	if !strings.HasPrefix(req.PathPattern, "/api/") {
		return errors.New("路径需以 /api/ 开头")
	}
	var perm model.AdminPermission
	if err := db.DB.First(&perm, req.PermissionID).Error; err != nil {
		return errors.New("权限不存在")
	}
	var n int64
	db.DB.Model(&model.AdminAPI{}).Where("method = ? AND path_pattern = ?", req.Method, req.PathPattern).Count(&n)
	if n > 0 {
		return errors.New("相同方法与路径的接口已存在")
	}
	if req.Status == 0 {
		req.Status = 1
	}
	row := model.AdminAPI{
		Method: req.Method, PathPattern: req.PathPattern,
		PermissionID: req.PermissionID, Name: req.Name, Status: req.Status,
	}
	if err := db.DB.Create(&row).Error; err != nil {
		return err
	}
	return ReloadAPIRoutes()
}

func AdminAPIUpdate(id uint, req AdminAPISaveReq) error {
	var row model.AdminAPI
	if err := db.DB.First(&row, id).Error; err != nil {
		return err
	}
	req.Method = strings.ToUpper(strings.TrimSpace(req.Method))
	if !strings.HasPrefix(req.PathPattern, "/api/") {
		return errors.New("路径需以 /api/ 开头")
	}
	var perm model.AdminPermission
	if err := db.DB.First(&perm, req.PermissionID).Error; err != nil {
		return errors.New("权限不存在")
	}
	var n int64
	db.DB.Model(&model.AdminAPI{}).Where("method = ? AND path_pattern = ? AND id <> ?", req.Method, req.PathPattern, id).Count(&n)
	if n > 0 {
		return errors.New("相同方法与路径的接口已存在")
	}
	if err := db.DB.Model(&row).Updates(map[string]interface{}{
		"method": req.Method, "path_pattern": req.PathPattern,
		"permission_id": req.PermissionID, "name": req.Name, "status": req.Status,
	}).Error; err != nil {
		return err
	}
	return ReloadAPIRoutes()
}

func AdminAPIDelete(id uint) error {
	var row model.AdminAPI
	if err := db.DB.First(&row, id).Error; err != nil {
		return err
	}
	if err := db.DB.Delete(&row).Error; err != nil {
		return err
	}
	return ReloadAPIRoutes()
}

func AdminAPIReloadRoutes() error {
	return ReloadAPIRoutes()
}
