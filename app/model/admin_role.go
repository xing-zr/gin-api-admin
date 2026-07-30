package model

// AdminRole 角色
type AdminRole struct {
	_tableComment struct{}        `gorm:"-" comment:"后台角色表"`
	ID            uint            `gorm:"primaryKey;comment:主键" json:"id"`
	Name          string          `gorm:"size:64;not null;comment:角色名称" json:"name"`
	Code          string          `gorm:"size:64;not null;uniqueIndex;comment:角色编码" json:"code"`
	Remark        string          `gorm:"size:255;comment:备注" json:"remark"`
	Status        int8            `gorm:"not null;default:1;index;comment:状态，1启用0禁用" json:"status"`
	Menus         []AdminMenu       `gorm:"many2many:admin_role_menu;" json:"menus,omitempty"`
	Permissions   []AdminPermission `gorm:"many2many:admin_role_permission;" json:"permissions,omitempty"`
	Users         []AdminUser       `gorm:"many2many:admin_user_role;" json:"users,omitempty"`
	TimestampsIndex
}
