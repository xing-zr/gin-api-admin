package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminAPIController struct{}

func NewAdminAPIController() *AdminAPIController {
	return &AdminAPIController{}
}

func (h *AdminAPIController) List(c *gin.Context) {
	var req service.AdminAPIListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := service.AdminAPIList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

func (h *AdminAPIController) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	row, err := service.AdminAPIGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, row)
}

func (h *AdminAPIController) Create(c *gin.Context) {
	var req service.AdminAPISaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminAPICreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPIController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req service.AdminAPISaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminAPIUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPIController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := service.AdminAPIDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPIController) Reload(c *gin.Context) {
	if err := service.AdminAPIReloadRoutes(); err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, nil)
}
