package model

import "time"

// AdminOpLog 后台操作日志（非 GET 请求）
type AdminOpLog struct {
	_tableComment struct{} `gorm:"-" comment:"后台操作日志"`
	ID            uint      `gorm:"primaryKey;comment:主键" json:"id"`
	AdminUserID   uint      `gorm:"index;comment:操作人用户ID" json:"adminUserId"`
	Username      string    `gorm:"size:64;index;comment:操作人登录名" json:"username"`
	Method        string    `gorm:"size:16;index;comment:HTTP方法" json:"method"`
	Path          string    `gorm:"size:512;index;comment:请求路径" json:"path"`
	IP            string    `gorm:"size:64;comment:客户端IP" json:"ip"`
	UserAgent     string    `gorm:"type:text;comment:User-Agent" json:"userAgent"`
	RequestBody   string    `gorm:"type:text;comment:请求体摘要(截断)" json:"requestBody"`
	StatusCode    int       `gorm:"comment:HTTP响应状态码" json:"statusCode"`
	LatencyMs     int64     `gorm:"comment:耗时毫秒" json:"latencyMs"`
	CreatedAt     time.Time `gorm:"index;comment:记录时间" json:"createdAt"`
}
