package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminLoginLogController struct{}

func NewAdminLoginLogController() *AdminLoginLogController {
	return &AdminLoginLogController{}
}

func (h *AdminLoginLogController) List(c *gin.Context) {
	var req service.AdminLoginLogListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := service.AdminLoginLogList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}
