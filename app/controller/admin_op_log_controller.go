package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminOpLogController struct{}

func NewAdminOpLogController() *AdminOpLogController {
	return &AdminOpLogController{}
}

func (h *AdminOpLogController) List(c *gin.Context) {
	var req service.AdminOpLogListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := service.AdminOpLogList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}
