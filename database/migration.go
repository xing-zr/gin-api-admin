package database

import (
	"log"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
)

func Migration() {
	err := db.Migrate(db.DB, GetModels()...)
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
}

// GetModels 返回对象map
func GetModels() []any {
	return []any{
		&model.Users{},
		&model.AdminUser{},
		&model.AdminDept{},
		&model.AdminRole{},
		&model.AdminMenu{},
		&model.AdminPermission{},
		&model.AdminAPI{},
		&model.AdminUserRole{},
		&model.AdminRoleMenu{},
		&model.AdminRolePermission{},
		&model.AdminLoginLog{},
		&model.AdminOpLog{},
	}
}
