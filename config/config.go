package config

import (
	"log"
	"path/filepath"
	"strings"

	viperlib "github.com/spf13/viper"
)

var viper *viperlib.Viper

// Path 路径配置
type Path struct {
	Root    string `mapstructure:"root_path"`
	App     string
	Public  string
	Runtime string
	Log     string
}

// DB 数据库配置
type DB struct {
	DBDriver string `mapstructure:"db_driver"`
	Host     string `mapstructure:"host"`
	Name     string `mapstructure:"name"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Prefix   string `mapstructure:"prefix"`
}

// Redis Redis配置
type Redis struct {
	Host            string   `mapstructure:"host"`
	Password        string   `mapstructure:"password"`
	Prefix          string   `mapstructure:"prefix"`
	DefaultDB       int      `mapstructure:"default_db"`
	SentinelService string   `mapstructure:"sentinel_service"`
	SentinelAddrs   []string `mapstructure:"sentinel_addrs"`
}

// Logger 日志文件相关配置
type Logger struct {
	Filename  string `mapstructure:"filename"`
	LogType   string `mapstructure:"log_type"`
	LogLevel  string `mapstructure:"log_level"`
	MaxSize   int    `mapstructure:"max_size"`
	MaxBackup int    `mapstructure:"max_backup"`
	MaxAge    int    `mapstructure:"max_age"`
	Compress  bool   `mapstructure:"compress"`
}

// JWT JWT 配置
type JWT struct {
	Secret             string `mapstructure:"secret"`
	ExpireHours        int    `mapstructure:"expire_hours"`
	RefreshExpireHours int    `mapstructure:"refresh_expire_hours"`
}

// Config 配置聚合
type Config struct {
	AppDebug       bool     `mapstructure:"app_debug"`
	StackDebug     bool     `mapstructure:"stack_debug"`
	HttpPort       string   `mapstructure:"http_port"`
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	Path           Path     `mapstructure:"path"`
	DB             DB       `mapstructure:"db"`
	Redis          Redis    `mapstructure:"redis"`
	Logger         Logger   `mapstructure:"logger"`
	JWT            JWT      `mapstructure:"jwt"`
}

var Conf Config

func Init(configPath string) {
	// create viper instance
	viper = viperlib.New()
	viper.SetConfigName("config.yaml")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configPath)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	if err := viper.Unmarshal(&Conf); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	if Conf.DB.DBDriver == "" {
		if v := viper.GetString("dbdriver"); v != "" {
			Conf.DB.DBDriver = v
		}
	}
	Conf.DB.DBDriver = strings.ToLower(Conf.DB.DBDriver)
	if Conf.JWT.ExpireHours <= 0 {
		Conf.JWT.ExpireHours = 72
	}
	if Conf.JWT.RefreshExpireHours <= 0 {
		Conf.JWT.RefreshExpireHours = 168
	}
	if Conf.Logger.Filename == "" {
		Conf.Logger.Filename = "logs.log"
	}
	if Conf.Logger.LogType == "" {
		Conf.Logger.LogType = "daily"
	}
	if Conf.Logger.LogLevel == "" {
		Conf.Logger.LogLevel = "info"
	}
	if Conf.Logger.MaxSize == 0 {
		Conf.Logger.MaxSize = 64
	}
	if Conf.Logger.MaxBackup == 0 {
		Conf.Logger.MaxBackup = 5
	}
	if Conf.Logger.MaxAge == 0 {
		Conf.Logger.MaxAge = 30
	}

	// 定义路径
	Conf.Path.App = Conf.Path.Root + string(filepath.Separator) + "app"
	Conf.Path.Public = Conf.Path.Root + string(filepath.Separator) + "public"
	Conf.Path.Runtime = Conf.Path.Root + string(filepath.Separator) + "runtime"
	Conf.Path.Log = Conf.Path.Runtime + string(filepath.Separator) + "logs"

	Validate()
}

var weakJWTSecrets = []string{
	"",
	"change-me-in-config",
	"change-this-to-a-long-random-string",
	"secret",
	"jwt-secret",
}

// Validate 生产环境关键配置校验。
func Validate() {
	if Conf.AppDebug {
		return
	}
	secret := Conf.JWT.Secret
	weak := len(secret) < 32
	if !weak {
		lower := strings.ToLower(strings.TrimSpace(secret))
		for _, w := range weakJWTSecrets {
			if w != "" && lower == w {
				weak = true
				break
			}
		}
	}
	if weak {
		log.Fatal("[fatal] jwt.secret must be a strong random string (32+ chars) when app_debug is false")
	}
}
