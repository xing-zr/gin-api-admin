package service

import (
	"errors"
	"sort"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type AdminMenuSaveReq struct {
	ParentID  uint   `json:"parentId"`
	Name      string `json:"name" binding:"required,max=64"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Redirect  string `json:"redirect"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	Hidden    bool   `json:"hidden"`
	Perms     string `json:"perms"`
	MenuType  int8   `json:"menuType"`
}

// AdminMenuTree 构建完整菜单树（供 GET /admin/menus、/admin/menus/tree 使用）
func AdminMenuTree() ([]MenuTree, error) {
	var flat []model.AdminMenu
	if err := db.DB.Order("sort ASC, id ASC").Find(&flat).Error; err != nil {
		return nil, err
	}
	return BuildMenuTree(flat), nil
}

func AdminMenuGet(id uint) (*model.AdminMenu, error) {
	var m model.AdminMenu
	if err := db.DB.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func permissionIDForCode(code string) *uint {
	if code == "" {
		return nil
	}
	var p model.AdminPermission
	if err := db.DB.Where("code = ?", code).First(&p).Error; err != nil {
		return nil
	}
	return &p.ID
}

func AdminMenuCreate(req AdminMenuSaveReq) error {
	if req.MenuType == 0 {
		req.MenuType = 2
	}
	pid := permissionIDForCode(req.Perms)
	m := model.AdminMenu{
		ParentID: req.ParentID, Name: req.Name, Path: req.Path, Component: req.Component,
		Redirect: req.Redirect, Icon: req.Icon, Sort: req.Sort, Hidden: req.Hidden,
		Perms: req.Perms, MenuType: req.MenuType, PermissionID: pid,
	}
	return db.DB.Create(&m).Error
}

func AdminMenuUpdate(id uint, req AdminMenuSaveReq) error {
	var m model.AdminMenu
	if err := db.DB.First(&m, id).Error; err != nil {
		return err
	}
	if id == req.ParentID {
		return errors.New("父级不能为自己")
	}
	if req.MenuType == 0 {
		req.MenuType = 2
	}
	return db.DB.Model(&m).Updates(map[string]interface{}{
		"parent_id": req.ParentID, "name": req.Name, "path": req.Path, "component": req.Component,
		"redirect": req.Redirect, "icon": req.Icon, "sort": req.Sort, "hidden": req.Hidden,
		"perms": req.Perms, "menu_type": req.MenuType, "permission_id": permissionIDForCode(req.Perms),
	}).Error
}

func AdminMenuDelete(id uint) error {
	var n int64
	db.DB.Model(&model.AdminMenu{}).Where("parent_id = ?", id).Count(&n)
	if n > 0 {
		return errors.New("请先删除子菜单")
	}
	return db.DB.Delete(&model.AdminMenu{}, id).Error
}

// AdminMenuFlatSorted 菜单扁平列表（供 GET /admin/menus/flat，统计等场景）
func AdminMenuFlatSorted() ([]model.AdminMenu, error) {
	var flat []model.AdminMenu
	if err := db.DB.Order("sort ASC, id ASC").Find(&flat).Error; err != nil {
		return nil, err
	}
	sort.Slice(flat, func(i, j int) bool {
		if flat[i].Sort != flat[j].Sort {
			return flat[i].Sort < flat[j].Sort
		}
		return flat[i].ID < flat[j].ID
	})
	return flat, nil
}
