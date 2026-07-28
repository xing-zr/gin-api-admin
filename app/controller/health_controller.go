package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"github.com/xing-zr/gin-api-admin/internal/redis"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

// Healthz 存活探针：进程可响应即可。
func (h *HealthController) Healthz(c *gin.Context) {
	response.OK(c, gin.H{"status": "ok"})
}

// Readyz 就绪探针：检查数据库与 Redis。
func (h *HealthController) Readyz(c *gin.Context) {
	checks := gin.H{}

	sqlDB, err := db.DB.DB()
	if err != nil {
		checks["database"] = err.Error()
		response.JSON(c, http.StatusServiceUnavailable, response.CodeError, "not ready", checks)
		return
	}
	if err := sqlDB.Ping(); err != nil {
		checks["database"] = err.Error()
		response.JSON(c, http.StatusServiceUnavailable, response.CodeError, "not ready", checks)
		return
	}
	checks["database"] = "ok"

	if err := redis.Redis.Ping(c.Request.Context()).Err(); err != nil {
		checks["redis"] = err.Error()
		response.JSON(c, http.StatusServiceUnavailable, response.CodeError, "not ready", checks)
		return
	}
	checks["redis"] = "ok"

	response.OK(c, gin.H{"status": "ready", "checks": checks})
}
