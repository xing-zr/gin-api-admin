package model

import "time"

// AdminLoginLog 后台登录日志
type AdminLoginLog struct {
	_tableComment struct{} `gorm:"-" comment:"后台登录日志"`
	ID            uint      `gorm:"primaryKey;comment:主键" json:"id"`
	AdminUserID   uint      `gorm:"index;comment:用户ID，未匹配到用户时为0" json:"adminUserId"`
	Username      string    `gorm:"size:64;index;comment:登录名" json:"username"`
	IP            string    `gorm:"size:64;comment:客户端IP" json:"ip"`
	UserAgent     string    `gorm:"type:text;comment:User-Agent" json:"userAgent"`
	Status        int8      `gorm:"not null;index;comment:状态，1成功0失败" json:"status"`
	Msg           string    `gorm:"size:255;comment:失败原因或备注" json:"msg"`
	CreatedAt     time.Time `gorm:"index;comment:登录时间" json:"createdAt"`
}
