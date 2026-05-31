package model

// AdminPermission 权限定义（系统能力清单）
type AdminPermission struct {
	_tableComment struct{} `gorm:"-" comment:"后台权限表"`
	ID            uint     `gorm:"primaryKey;comment:主键" json:"id"`
	Code          string   `gorm:"size:128;not null;uniqueIndex;comment:权限标识" json:"code"`
	Name          string   `gorm:"size:64;not null;comment:权限名称" json:"name"`
	Module        string   `gorm:"size:64;not null;index;comment:模块分组" json:"module"`
	PermType      int8     `gorm:"not null;default:1;comment:1菜单2按钮3API4其他" json:"permType"`
	Status        int8     `gorm:"not null;default:1;index;comment:1启用0禁用" json:"status"`
	Sort          int      `gorm:"not null;default:0;comment:排序" json:"sort"`
	Remark        string   `gorm:"size:255;comment:备注" json:"remark"`
	TimestampsIndex
}
