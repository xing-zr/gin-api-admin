package logger

import (
	"encoding/json"
	"github.com/xing-zr/gin-api-admin/internal/logger"
	"go.uber.org/zap"
)

func Dump(value interface{}, msg ...string) {
	valueString := jsonString(value)
	// 判断第二个参数是否传参 msg
	if len(msg) > 0 {
		logger.Logger.Warn("Dump", zap.String(msg[0], valueString))
	} else {
		logger.Logger.Warn("Dump", zap.String("data", valueString))
	}
}

func LogIf(err error) {
	if err != nil {
		logger.Logger.Error("Error Occurred:", zap.Error(err))
	}
}

func Error(moduleName string, fields ...zap.Field) {
	logger.Logger.Error(moduleName, fields...)
}

func jsonString(value interface{}) string {
	b, err := json.Marshal(value)
	if err != nil {
		logger.Logger.Error("Logger", zap.String("JSON marshal error", err.Error()))
	}
	return string(b)
}
