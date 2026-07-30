package model

// AdminUserRole 用户-角色关联
type AdminUserRole struct {
	_tableComment struct{} `gorm:"-" comment:"后台用户角色关联表"`
	AdminUserID   uint     `gorm:"primaryKey;comment:用户ID" json:"adminUserId"`
	AdminRoleID   uint     `gorm:"primaryKey;comment:角色ID" json:"adminRoleId"`
}

func (AdminUserRole) TableName() string {
	return "admin_user_role"
}
