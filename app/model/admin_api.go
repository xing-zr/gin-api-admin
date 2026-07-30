package model

// AdminAPI 接口与权限映射
type AdminAPI struct {
	_tableComment struct{}        `gorm:"-" comment:"后台接口权限映射表"`
	ID            uint            `gorm:"primaryKey;comment:主键" json:"id"`
	Method        string          `gorm:"size:16;not null;comment:HTTP方法" json:"method"`
	PathPattern   string          `gorm:"size:255;not null;comment:路由模式" json:"pathPattern"`
	PermissionID  uint            `gorm:"not null;index;comment:权限ID" json:"permissionId"`
	Permission    AdminPermission `gorm:"-" json:"permission,omitempty"` // 非库外键，业务代码填充
	Name          string          `gorm:"size:64;not null;comment:接口说明" json:"name"`
	Status        int8            `gorm:"not null;default:1;index;comment:1启用0禁用" json:"status"`
	TimestampsIndex
}
