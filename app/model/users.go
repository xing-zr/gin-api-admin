package model

import (
	"database/sql"
)

// Users 用户表
type Users struct {
	_tableComment struct{} `gorm:"-" comment:"业务用户表"`
	Uid             uint64 `gorm:"primaryKey;comment:用户ID"`
	Username        string `gorm:"size:100;not null;uniqueIndex;comment:用户名"`
	Phone           sql.NullString `gorm:"size:60;uniqueIndex;comment:用户手机号"`
	Password        sql.NullString `gorm:"size:64;comment:密码"`
	Salt            sql.NullString `gorm:"type:char(6);comment:密码盐"`
	LastLogin       sql.NullTime   `gorm:"comment:最后登录时间"`
	Lastloginip     sql.NullString `gorm:"size:15;comment:最后登录IP"`
	Plat            sql.NullString `gorm:"size:10;comment:注册平台来源"`
	IsTest          uint8          `gorm:"not null;default:0;comment:测试用户标记位，1为测试用户"`
	IsHack          uint8          `gorm:"not null;default:0;comment:风险用户标记位，1为风险用户"`
	Nickname        sql.NullString `gorm:"size:100;uniqueIndex;comment:昵称"`
	Avatar          sql.NullString `gorm:"type:text;comment:头像"`
	Email           sql.NullString `gorm:"size:100;comment:用户邮箱"`
	Birthday        sql.NullTime   `gorm:"type:date;comment:出生年月"`
	Sex             sql.NullInt16  `gorm:"comment:性别，1男，2女"`
	CardtypeId      uint8          `gorm:"not null;default:0;comment:证件类型id"`
	CardNum         sql.NullString `gorm:"size:60;comment:证件号码"`
	SsysId          uint32         `gorm:"not null;default:0;comment:来源系统id"`
	TimestampsIndex
}
