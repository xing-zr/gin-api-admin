package db

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/xing-zr/gin-api-admin/config"
	"github.com/xing-zr/gin-api-admin/internal/db/dbmysql"
	"github.com/xing-zr/gin-api-admin/internal/db/dbpostgres"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgconn"

	"gorm.io/gorm"
)

// DB 默认数据库
var DB *gorm.DB

func Init() {
	switch strings.ToLower(config.Conf.DB.DBDriver) {
	case "mysql":
		DB = dbmysql.CommonConnect(dbmysql.Dsn(config.Conf.DB.Username, config.Conf.DB.Password, config.Conf.DB.Host, config.Conf.DB.Name), config.Conf.DB.Prefix)
	case "postgresql":
		DB = dbpostgres.CommonConnect(dbpostgres.Dsn(config.Conf.DB.Username, config.Conf.DB.Password, config.Conf.DB.Host, config.Conf.DB.Name), config.Conf.DB.Prefix)
	default:
		log.Fatalf("[fatal] %s\n", "db_driver is not supported")
	}
}

func IsMysql() bool {
	return strings.ToLower(config.Conf.DB.DBDriver) == "mysql"
}

func IsPostgresql() bool {
	return strings.ToLower(config.Conf.DB.DBDriver) == "postgresql"
}

// TruncateTable 截断数据表
func TruncateTable(DB *gorm.DB, dbModel interface{}) {
	stmt := &gorm.Statement{DB: DB}
	_ = stmt.Parse(dbModel)
	DB.Exec(fmt.Sprintf("TRUNCATE TABLE %s", stmt.Schema.Table))
	if IsPostgresql() {
		// 重置自增ID
		DB.Exec(fmt.Sprintf("ALTER SEQUENCE %s_%s_seq RESTART WITH 1", stmt.Schema.Table, stmt.Schema.PrimaryFields[0].DBName))
	}
}

// TableNotExist 表格不存在错误
func TableNotExist(err error) bool {
	if IsMysql() {
		mysqlErr, ok := err.(*mysql.MySQLError)
		return ok && "1146" == fmt.Sprintf("%d", mysqlErr.Number) && "42S02" == fmt.Sprintf("%s", mysqlErr.SQLState)
	}
	if IsPostgresql() {
		pgErr, ok := err.(*pgconn.PgError)
		return ok && "42P01" == pgErr.Code
	}
	return false
}

// tableCommentFromModel 读取模型首字段 _tableComment 上的 comment 标签
func tableCommentFromModel(d interface{}) string {
	v := reflect.ValueOf(d)
	modelType := reflect.Indirect(v).Type()
	if modelType.NumField() == 0 {
		return ""
	}
	f := modelType.Field(0)
	if f.Name != "_tableComment" {
		return ""
	}
	return strings.TrimSpace(f.Tag.Get("comment"))
}

// Migrate 数据库迁移
func Migrate(db *gorm.DB, dst ...interface{}) error {
	if IsMysql() {
		for _, d := range dst {
			var tableComment string
			var err error
			v := reflect.ValueOf(d)
			modelType := reflect.Indirect(v).Type()
			modelCommentField := modelType.Field(0)
			if modelCommentField.Name == "_tableComment" {
				tableComment = "COMMENT='" + modelCommentField.Tag.Get("comment") + "'"
			}
			err = db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 "+tableComment).AutoMigrate([]any{d}...)
			if err != nil {
				log.Fatalf("[fatal] %s\n", err)
			}
		}
		return nil
	}
	if IsPostgresql() {
		if err := db.AutoMigrate(dst...); err != nil {
			return err
		}
		// PG 不支持建表时带 COMMENT，需 AutoMigrate 后再执行 COMMENT ON TABLE
		for _, d := range dst {
			c := tableCommentFromModel(d)
			if c == "" {
				continue
			}
			stmt := &gorm.Statement{DB: db}
			if err := stmt.Parse(d); err != nil {
				return err
			}
			safe := strings.ReplaceAll(c, "'", "''")
			sql := fmt.Sprintf(`COMMENT ON TABLE "%s" IS '%s'`, stmt.Schema.Table, safe)
			if err := db.Exec(sql).Error; err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}
