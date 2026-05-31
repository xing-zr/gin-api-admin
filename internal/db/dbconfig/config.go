package dbconfig

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	loggerlib "github.com/xing-zr/gin-api-admin/internal/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"gorm.io/gorm/utils"
)

// DbpoolConfig 连接池配置
func DbpoolConfig(db *gorm.DB) {
	// 设置连接池
	sqlDB, err := db.DB()
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	sqlDB.SetMaxIdleConns(10)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(200)
	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
}

// GormConfig 返回数据库扩展配置
func GormConfig(dbPrefix string) *gorm.Config {
	return &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   dbPrefix, // 设置表前缀
			SingularTable: true,     // 禁用表名后拼s
		},
		//Logger: logger.Default.LogMode(logger.Silent),
		Logger: dblogger{
			infoStr:      logger.Green + "%s\n" + logger.Reset + logger.Green + "[Minfo] " + logger.Reset,
			warnStr:      logger.BlueBold + "%s\n" + logger.Reset + logger.Magenta + "[Mwarn] " + logger.Reset,
			errStr:       logger.Magenta + "%s\n" + logger.Reset + logger.Red + "[Merr] " + logger.Reset,
			traceStr:     logger.Green + "%s\n" + logger.Reset + logger.Yellow + "[%.3fms] " + logger.BlueBold + "[Tinfo] [rows:%v]" + logger.Reset + " %s",
			traceWarnStr: logger.Green + "%s " + logger.Yellow + "%s\n" + logger.Reset + logger.RedBold + "[Twarn] [%.3fms] " + logger.Yellow + "[rows:%v]" + logger.Magenta + " %s" + logger.Reset,
			traceErrStr:  logger.RedBold + "%s " + logger.MagentaBold + "%s\n" + logger.Reset + logger.Yellow + "[Terr] [%.3fms] " + logger.BlueBold + "[rows:%v]" + logger.Reset + " %s",

			// 无颜色版
			//infoStr      : "%s\n[Minfo] ",
			//warnStr      : "%s\n[Mwarn] ",
			//errStr       : "%s\n[Merr] ",
			//traceStr     : "%s\n[Tinfo][%.3fms] [rows:%v] %s",
			//traceWarnStr : "%s %s\n[Twarn][%.3fms] [rows:%v] %s",
			//traceErrStr  : "%s %s\n[Terr][%.3fms] [rows:%v] %s",
		}.LogMode(logger.Info),
		DisableForeignKeyConstraintWhenMigrating: true, // 禁用自动创建外键约束
	}
}

/*** 日志处理 ***/

// SlowThreshold 慢日志配置
const SlowThreshold = time.Second * 2

type dblogger struct {
	LogLevel                            logger.LogLevel
	infoStr, warnStr, errStr            string
	traceStr, traceErrStr, traceWarnStr string
}

// LogMode log mode
func (l dblogger) LogMode(level logger.LogLevel) logger.Interface {
	l.LogLevel = level
	return l
}

// Info print info
func (l dblogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Info {
		log.Printf(l.infoStr+msg, append([]interface{}{utils.FileWithLineNum()}, data...)...)
	}
}

// Warn print warn messages
func (l dblogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Warn {
		log.Printf(l.warnStr+msg, append([]interface{}{utils.FileWithLineNum()}, data...)...)
	}
}

// Error print error messages
func (l dblogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Error {
		log.Printf(l.errStr+msg, append([]interface{}{utils.FileWithLineNum()}, data...)...)
	}
}

// Trace print sql message
func (l dblogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= logger.Silent {
		return
	}

	var (
		logTitle string
		logMsg   string
	)

	elapsed := time.Since(begin)
	switch {
	case err != nil && l.LogLevel >= logger.Error && !errors.Is(err, logger.ErrRecordNotFound):
		sql, rows := fc()
		if gin.IsDebugging() {
			log.Printf(l.traceErrStr, utils.FileWithLineNum(), err, float64(elapsed.Nanoseconds())/1e6, rows, sql)
		}
		// sql错误日志
		logTitle = "sql_error"
		logMsg = fmt.Sprintf("%s\n[%.3fms] [rows:%v] %s", err.Error(), float64(elapsed.Nanoseconds())/1e6, rows, sql)
	case elapsed > SlowThreshold && l.LogLevel >= logger.Warn:
		sql, rows := fc()
		slowLog := fmt.Sprintf("SLOW SQL >= %v", SlowThreshold)
		if gin.IsDebugging() {
			log.Printf(l.traceWarnStr, utils.FileWithLineNum(), slowLog, float64(elapsed.Nanoseconds())/1e6, rows, sql)
		}
		// sql慢日志
		logTitle = "sql_slow"
		logMsg = fmt.Sprintf("[%.3fms] [rows:%v] %s", float64(elapsed.Nanoseconds())/1e6, rows, sql)
	case l.LogLevel == logger.Info:
		sql, rows := fc()
		regExclude := regexp.MustCompile(`(?i)(_access_log_|_rpc_service_log|_admin_fun)`) // 不需要记录或显示的sql
		if gin.IsDebugging() && regExclude.FindString(sql) == "" {
			log.Printf(l.traceStr, utils.FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, rows, sql)
		}
		// sql日志
		regSql := regexp.MustCompile(`(?i)(insert|update|delete|replace)`) // 需要记录的sql
		if regSql.FindString(sql) != "" && regExclude.FindString(sql) == "" {
			// 通过urlpath确定sql类型
			logTitle = "sql"
			regPath := regexp.MustCompile(`(?i)(panel|aapi)`)
			if c, ok := ctx.(*gin.Context); ok && regPath.FindString(c.FullPath()) != "" {
				logTitle = "sql_admin"
			}
			logMsg = fmt.Sprintf("[%.3fms] [rows:%v] %s", float64(elapsed.Nanoseconds())/1e6, rows, sql)
		}
	}

	// 记录日志
	if logTitle != "" && logMsg != "" {
		loggerlib.Logger.Warn(logMsg)
	}
}
