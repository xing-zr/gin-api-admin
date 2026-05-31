package service

import (
	"log"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

const uaMaxLen = 2000

// RecordLoginLog 写入登录日志（失败不影响登录流程）
func RecordLoginLog(adminUID uint, username, ip, userAgent string, status int8, msg string) {
	if len(userAgent) > uaMaxLen {
		userAgent = userAgent[:uaMaxLen]
	}
	lg := model.AdminLoginLog{
		AdminUserID: adminUID,
		Username:    username,
		IP:          ip,
		UserAgent:   userAgent,
		Status:      status,
		Msg:         msg,
	}
	if err := db.DB.Create(&lg).Error; err != nil {
		log.Printf("[login-log] insert failed: %v", err)
	}
}

type AdminLoginLogListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
	Status   *int8  `form:"status"`
}

func AdminLoginLogList(req AdminLoginLogListReq) (list []model.AdminLoginLog, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&model.AdminLoginLog{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("username LIKE ?", kw)
	}
	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return
}
