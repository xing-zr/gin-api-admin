package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/middleware"
	"github.com/xing-zr/gin-api-admin/app/router"
	"github.com/xing-zr/gin-api-admin/app/service"
	"github.com/xing-zr/gin-api-admin/config"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"github.com/xing-zr/gin-api-admin/internal/logger"
	"github.com/xing-zr/gin-api-admin/internal/redis"
)

type Server struct {
}

func Init(configPath string) {
	// 配置初始化
	config.Init(configPath)
	// 日志初始化
	logger.Init()
	// 数据库初始化
	db.Init()
	// redis初始化
	redis.Init()
}

func (h *Server) Run() {
	// 禁用控制台颜色
	gin.DisableConsoleColor()

	// 是否启用调试模式
	if config.Conf.AppDebug == false {
		gin.SetMode(gin.ReleaseMode)
	}

	// 初始化gin
	engine := gin.New()
	if err := engine.SetTrustedProxies(config.Conf.TrustedProxies); err != nil {
		log.Fatalf("[fatal] trusted_proxies: %s\n", err)
	}
	// 加载全局日志中间件
	engine.Use(gin.Logger())
	// 自定义异常处理
	engine.Use(middleware.Recovery())
	// 跨域配置
	engine.Use(middleware.Cors())

	// 加载 API 权限路由表
	if err := service.InitAPIRoutes(); err != nil {
		log.Fatalf("[fatal] init api routes: %s\n", err)
	}

	// 加载路由
	router.ApiRoute(engine)

	middleware.InitOpLogWorker()
	defer middleware.ShutdownOpLogWorker()

	// 初始化HTTP服务
	srv := &http.Server{
		Addr:              ":" + config.Conf.HttpPort,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		// 启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[fatal] listen: %s\n", err)
		}
	}()

	// 定义接收信号channel
	quit := make(chan os.Signal, 1)
	// 监听中断信号
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	// 监听到中断信号
	<-quit

	// 关闭Http服务
	log.Println("Shutdown Server ...")
	// 创建一个超时10秒的context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// 延迟释放超时context
	defer cancel()
	// 关闭服务，处理超时时间内的所有请求
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Http Server Shutdown:", err)
	}
	log.Println("Http Server exiting")
}
