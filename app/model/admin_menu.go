package model

// AdminMenu 菜单（含目录/菜单/按钮）
type AdminMenu struct {
	_tableComment struct{}         `gorm:"-" comment:"后台菜单表"`
	ID            uint             `gorm:"primaryKey;comment:主键" json:"id"`
	ParentID      uint             `gorm:"index;default:0;comment:父级菜单ID，0为顶级" json:"parentId"`
	Name          string           `gorm:"size:64;not null;comment:菜单名称" json:"name"`
	Path          string           `gorm:"size:255;comment:路由路径" json:"path"`
	Component     string           `gorm:"size:255;comment:前端组件路径" json:"component"`
	Redirect      string           `gorm:"size:255;comment:重定向地址" json:"redirect"`
	Icon          string           `gorm:"size:64;comment:图标名(Element Plus)" json:"icon"`
	Sort          int              `gorm:"default:0;index;comment:排序，升序" json:"sort"`
	Hidden        bool             `gorm:"default:false;comment:是否隐藏" json:"hidden"`
	PermissionID  *uint            `gorm:"index;comment:关联权限ID" json:"permissionId"`
	Permission    *AdminPermission `gorm:"-" json:"permission,omitempty"` // 非库外键，业务代码填充
	Perms         string           `gorm:"size:128;comment:权限标识" json:"perms"`
	MenuType      int8             `gorm:"not null;default:2;comment:类型，1目录2菜单3按钮" json:"menuType"`
	TimestampsIndex
}
