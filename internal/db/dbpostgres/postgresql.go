package dbpostgres

import (
	"fmt"
	"github.com/xing-zr/gin-api-admin/internal/db/dbconfig"
	"log"
	"strings"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

// CommonConnect 通用数据库连接
func CommonConnect(dbDsn string, dbPrefix string) *gorm.DB {
	// 创建数据库连接
	db, err := gorm.Open(postgresqlNew(dbDsn), dbconfig.GormConfig(dbPrefix))
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	// 连接池配置
	dbconfig.DbpoolConfig(db)

	return db
}

// Dsn 取得数据库DSN
func Dsn(dbUsername string, dbPassword string, dbHost string, dbName string) string {
	hostInfo := strings.Split(dbHost, ":")
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai", hostInfo[0], dbUsername, dbPassword, dbName, hostInfo[1])
}

// postgresqlNew 返回postgresql连接
func postgresqlNew(dbDsn string) gorm.Dialector {
	return postgres.New(postgres.Config{
		DSN: dbDsn,
		// PreferSimpleProtocol: true, // disables implicit prepared statement usage
		// WithoutReturning: false,
	})
}
