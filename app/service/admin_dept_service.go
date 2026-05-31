package service

import (
	"errors"
	"sort"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type AdminDeptSaveReq struct {
	ParentID uint   `json:"parentId"`
	Name     string `json:"name" binding:"required,max=64"`
	Sort     int    `json:"sort"`
	Status   int8   `json:"status"`
	Remark   string `json:"remark"`
}

type AdminDeptTree struct {
	ID       uint            `json:"id"`
	ParentID uint            `json:"parentId"`
	Name     string          `json:"name"`
	Sort     int             `json:"sort"`
	Status   int8            `json:"status"`
	Remark   string          `json:"remark"`
	Children []AdminDeptTree `json:"children,omitempty"`
}

func BuildDeptTree(flat []model.AdminDept) []AdminDeptTree {
	byParent := make(map[uint][]model.AdminDept)
	for _, d := range flat {
		byParent[d.ParentID] = append(byParent[d.ParentID], d)
	}
	var build func(pid uint) []AdminDeptTree
	build = func(pid uint) []AdminDeptTree {
		list := byParent[pid]
		sort.Slice(list, func(i, j int) bool {
			if list[i].Sort == list[j].Sort {
				return list[i].ID < list[j].ID
			}
			return list[i].Sort < list[j].Sort
		})
		out := make([]AdminDeptTree, 0, len(list))
		for _, d := range list {
			out = append(out, AdminDeptTree{
				ID:       d.ID,
				ParentID: d.ParentID,
				Name:     d.Name,
				Sort:     d.Sort,
				Status:   d.Status,
				Remark:   d.Remark,
				Children: build(d.ID),
			})
		}
		return out
	}
	return build(0)
}

func AdminDeptTreeList() ([]AdminDeptTree, error) {
	var flat []model.AdminDept
	if err := db.DB.Order("sort ASC, id ASC").Find(&flat).Error; err != nil {
		return nil, err
	}
	return BuildDeptTree(flat), nil
}

func AdminDeptAll() ([]model.AdminDept, error) {
	var list []model.AdminDept
	if err := db.DB.Order("sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func AdminDeptGet(id uint) (*model.AdminDept, error) {
	var d model.AdminDept
	if err := db.DB.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func AdminDeptCreate(req AdminDeptSaveReq) error {
	d := model.AdminDept{
		ParentID: req.ParentID,
		Name:     req.Name,
		Sort:     req.Sort,
		Status:   req.Status,
		Remark:   req.Remark,
	}
	return db.DB.Create(&d).Error
}

func AdminDeptUpdate(id uint, req AdminDeptSaveReq) error {
	var d model.AdminDept
	if err := db.DB.First(&d, id).Error; err != nil {
		return err
	}
	if id == req.ParentID {
		return errors.New("父级不能为自己")
	}
	return db.DB.Model(&d).Updates(map[string]interface{}{
		"parent_id": req.ParentID,
		"name":      req.Name,
		"sort":      req.Sort,
		"status":    req.Status,
		"remark":    req.Remark,
	}).Error
}

func AdminDeptDelete(id uint) error {
	var n int64
	db.DB.Model(&model.AdminDept{}).Where("parent_id = ?", id).Count(&n)
	if n > 0 {
		return errors.New("请先删除子部门")
	}
	db.DB.Model(&model.AdminUser{}).Where("dept_id = ?", id).Count(&n)
	if n > 0 {
		return errors.New("该部门下存在用户，无法删除")
	}
	return db.DB.Delete(&model.AdminDept{}, id).Error
}
