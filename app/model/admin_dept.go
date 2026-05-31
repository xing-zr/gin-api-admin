package model

// AdminDept 部门（支持多层级）
type AdminDept struct {
	_tableComment struct{} `gorm:"-" comment:"后台部门表"`
	ID            uint     `gorm:"primaryKey;comment:主键" json:"id"`
	ParentID      uint     `gorm:"index;default:0;comment:父级部门ID，0为顶级" json:"parentId"`
	Name          string   `gorm:"size:64;not null;comment:部门名称" json:"name"`
	Sort          int      `gorm:"default:0;index;comment:排序，升序" json:"sort"`
	Status        int8     `gorm:"not null;default:1;index;comment:状态，1启用0禁用" json:"status"`
	Remark        string   `gorm:"size:255;comment:备注" json:"remark"`
	TimestampsIndex
}
