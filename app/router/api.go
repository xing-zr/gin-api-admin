package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/controller"
	"github.com/xing-zr/gin-api-admin/app/middleware"
)

func ApiRoute(engine *gin.Engine) {
	healthCtl := controller.NewHealthController()
	engine.GET("/healthz", healthCtl.Healthz)
	engine.GET("/readyz", healthCtl.Readyz)

	api := engine.Group("/api")

	authCtl := controller.NewAuthController()
	auth := api.Group("/auth")
	auth.GET("/captcha", middleware.RateLimit(30, time.Minute), authCtl.Captcha)
	auth.POST("/login", middleware.RateLimit(10, time.Minute), authCtl.Login)
	auth.POST("/refresh", middleware.RateLimit(30, time.Minute), authCtl.Refresh)
	auth.POST("/logout", middleware.JWTAuth(), authCtl.Logout)
	auth.PUT("/password", middleware.JWTAuth(), authCtl.ChangePassword)
	auth.GET("/profile", middleware.JWTAuth(), authCtl.Profile)

	admin := api.Group("/admin")
	admin.Use(middleware.JWTAuth())
	admin.Use(middleware.ActiveUser())
	admin.Use(middleware.RBAC())
	admin.Use(middleware.AdminOpLog())

	permCtl := controller.NewAdminPermissionController()
	admin.GET("/permissions/tree", permCtl.Tree)
	admin.GET("/permissions/flat", permCtl.Flat)
	admin.GET("/permissions/all", permCtl.All)
	admin.GET("/permissions", permCtl.List)
	admin.GET("/permissions/:id", permCtl.Get)
	admin.POST("/permissions", permCtl.Create)
	admin.PUT("/permissions/:id", permCtl.Update)
	admin.DELETE("/permissions/:id", permCtl.Delete)

	apiCtl := controller.NewAdminAPIController()
	admin.GET("/apis", apiCtl.List)
	admin.GET("/apis/:id", apiCtl.Get)
	admin.POST("/apis", apiCtl.Create)
	admin.POST("/apis/reload", apiCtl.Reload)
	admin.PUT("/apis/:id", apiCtl.Update)
	admin.DELETE("/apis/:id", apiCtl.Delete)

	userCtl := controller.NewAdminUserController()
	admin.GET("/users", userCtl.List)
	admin.GET("/users/:id", userCtl.Get)
	admin.POST("/users", userCtl.Create)
	admin.PUT("/users/:id", userCtl.Update)
	admin.DELETE("/users/:id", userCtl.Delete)

	roleCtl := controller.NewAdminRoleController()
	admin.GET("/roles/all", roleCtl.All)
	admin.GET("/roles", roleCtl.List)
	admin.GET("/roles/:id", roleCtl.Get)
	admin.POST("/roles", roleCtl.Create)
	admin.PUT("/roles/:id", roleCtl.Update)
	admin.DELETE("/roles/:id", roleCtl.Delete)

	menuCtl := controller.NewAdminMenuController()
	admin.GET("/menus", menuCtl.Tree)
	admin.GET("/menus/tree", menuCtl.Tree)
	admin.GET("/menus/flat", menuCtl.Flat)
	admin.GET("/menus/:id", menuCtl.Get)
	admin.POST("/menus", menuCtl.Create)
	admin.PUT("/menus/:id", menuCtl.Update)
	admin.DELETE("/menus/:id", menuCtl.Delete)

	deptCtl := controller.NewAdminDeptController()
	admin.GET("/depts", deptCtl.Tree)
	admin.GET("/depts/tree", deptCtl.Tree)
	admin.GET("/depts/all", deptCtl.All)
	admin.GET("/depts/:id", deptCtl.Get)
	admin.POST("/depts", deptCtl.Create)
	admin.PUT("/depts/:id", deptCtl.Update)
	admin.DELETE("/depts/:id", deptCtl.Delete)

	loginLogCtl := controller.NewAdminLoginLogController()
	admin.GET("/login-logs", loginLogCtl.List)

	opLogCtl := controller.NewAdminOpLogController()
	admin.GET("/op-logs", opLogCtl.List)

	runtimeLogCtl := controller.NewAdminRuntimeLogController()
	admin.GET("/runtime-logs", runtimeLogCtl.List)
	admin.GET("/runtime-logs/content", runtimeLogCtl.Content)
}
