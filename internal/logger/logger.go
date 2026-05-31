package logger

import (
	"github.com/xing-zr/gin-api-admin/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"log"
	"os"
	"strings"
	"time"
)

var Logger *zap.Logger

func Init() {
	// 设置日志等级
	logLevel := new(zapcore.Level)
	if err := logLevel.UnmarshalText([]byte(config.Conf.Logger.LogLevel)); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}

	var core zapcore.Core
	// 文件输出
	fileEncoder := getJsonEncoder()
	fileWriter := getFileWriter(
		config.Conf.Logger.Filename,
		config.Conf.Logger.MaxSize,
		config.Conf.Logger.MaxBackup,
		config.Conf.Logger.MaxAge,
		config.Conf.Logger.Compress,
		config.Conf.Logger.LogType,
	)
	if config.Conf.AppDebug {
		// 终端输出
		consoleEncoder := getConsoleEncoder() // 带颜色
		consoleWriter := zapcore.AddSync(os.Stdout)
		// 合并两种输出
		core = zapcore.NewTee(
			zapcore.NewCore(consoleEncoder, consoleWriter, logLevel),
			zapcore.NewCore(fileEncoder, fileWriter, logLevel),
		)
	} else {
		core = zapcore.NewCore(fileEncoder, fileWriter, logLevel)
	}

	// 初始化 Logger
	Logger = zap.New(core,
		zap.AddCaller(),                   // 调用文件和行号，内部使用 runtime.Caller
		zap.AddCallerSkip(1),              // 封装了一层，调用文件去除一层(runtime.Caller(1))
		zap.AddStacktrace(zap.ErrorLevel), // Error 时才会显示 stacktrace
	)

	// 将自定义的 logger 替换为全局的 logger
	zap.ReplaceGlobals(Logger)
}

// customTimeEncoder 自定义友好的时间格式
func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05"))
}

var encoderConfig = zapcore.EncoderConfig{
	TimeKey:        "time",
	LevelKey:       "level",
	NameKey:        "logger",
	CallerKey:      "caller",
	FunctionKey:    zapcore.OmitKey,
	MessageKey:     "message",
	StacktraceKey:  "stacktrace",
	LineEnding:     zapcore.DefaultLineEnding,
	EncodeLevel:    zapcore.CapitalLevelEncoder,
	EncodeTime:     customTimeEncoder,
	EncodeDuration: zapcore.SecondsDurationEncoder,
	EncodeCaller:   zapcore.ShortCallerEncoder,
}

// getConsoleEncoder 获取控制台编码器
func getConsoleEncoder() zapcore.Encoder {
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	return zapcore.NewConsoleEncoder(encoderConfig)

}

// getJsonEncoder 获取JSON编码器
func getJsonEncoder() zapcore.Encoder {
	return zapcore.NewJSONEncoder(encoderConfig)
}

// getFileWriter 日志记录文件
func getFileWriter(filename string, maxSize, maxBackup, maxAge int, compress bool, logType string) zapcore.WriteSyncer {

	// 如果配置了按照日期记录日志文件
	if logType == "daily" {
		logname := time.Now().Format("2006-01/02.log")
		filename = strings.ReplaceAll(filename, "logs.log", logname)
	}
	// 滚动日志
	lumberJackLogger := &lumberjack.Logger{
		Filename:   config.Conf.Path.Runtime + "/" + filename,
		MaxSize:    maxSize,
		MaxBackups: maxBackup,
		MaxAge:     maxAge,
		Compress:   compress,
	}

	return zapcore.AddSync(lumberJackLogger)
}
