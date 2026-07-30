package model

// AdminRolePermission 角色-权限关联
type AdminRolePermission struct {
	_tableComment struct{} `gorm:"-" comment:"后台角色权限关联表"`
	AdminRoleID       uint `gorm:"primaryKey;comment:角色ID" json:"adminRoleId"`
	AdminPermissionID uint `gorm:"primaryKey;comment:权限ID" json:"adminPermissionId"`
}

func (AdminRolePermission) TableName() string {
	return "admin_role_permission"
}
