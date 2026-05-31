package logger

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/xing-zr/gin-api-admin/config"
	internallogger "github.com/xing-zr/gin-api-admin/internal/logger"
)

func TestMain(m *testing.M) {
	_, thisFile, _, _ := runtime.Caller(0)
	dir := filepath.Dir(thisFile)
	config.Init(filepath.Join(dir, "testdata"))
	internallogger.Init()
	os.Exit(m.Run())
}

func TestDump(t *testing.T) {
	Dump("hello world")
}

func TestLogIf(t *testing.T) {
	LogIf(errors.New("this is a error"))
}
