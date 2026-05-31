package model

// AdminUser 后台用户
type AdminUser struct {
	_tableComment struct{}    `gorm:"-" comment:"后台用户表"`
	ID            uint        `gorm:"primaryKey;comment:主键" json:"id"`
	Username      string      `gorm:"size:64;not null;uniqueIndex;comment:登录用户名" json:"username"`
	Password      string      `gorm:"size:255;not null;comment:密码(bcrypt)" json:"-"`
	Nickname      string      `gorm:"size:64;comment:昵称" json:"nickname"`
	Avatar        string      `gorm:"size:255;comment:头像URL" json:"avatar"`
	Status        int8        `gorm:"not null;default:1;index;comment:状态，1启用0禁用" json:"status"`
	DeptID        *uint       `gorm:"index;comment:所属部门ID，可空" json:"deptId"`
	Dept          *AdminDept  `gorm:"foreignKey:DeptID" json:"dept,omitempty"`
	Roles         []AdminRole `gorm:"many2many:admin_user_role;" json:"roles"`
	TimestampsIndex
}
