package service

import (
	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

type AdminOpLogListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

func AdminOpLogList(req AdminOpLogListReq) (list []model.AdminOpLog, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminOpLog{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("username LIKE ? OR path LIKE ? OR method LIKE ?", kw, kw, kw)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return
}
