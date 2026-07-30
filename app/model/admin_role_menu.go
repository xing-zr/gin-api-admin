package model

// AdminRoleMenu 角色-菜单关联
type AdminRoleMenu struct {
	_tableComment struct{} `gorm:"-" comment:"后台角色菜单关联表"`
	AdminRoleID   uint     `gorm:"primaryKey;comment:角色ID" json:"adminRoleId"`
	AdminMenuID   uint     `gorm:"primaryKey;comment:菜单ID" json:"adminMenuId"`
}

func (AdminRoleMenu) TableName() string {
	return "admin_role_menu"
}
