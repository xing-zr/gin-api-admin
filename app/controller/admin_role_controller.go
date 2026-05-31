package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminRoleController struct{}

func NewAdminRoleController() *AdminRoleController {
	return &AdminRoleController{}
}

func (h *AdminRoleController) List(c *gin.Context) {
	var req service.AdminRoleListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := service.AdminRoleList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

func (h *AdminRoleController) All(c *gin.Context) {
	list, err := service.AdminRoleAll()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminRoleController) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	r, err := service.AdminRoleGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, r)
}

func (h *AdminRoleController) Create(c *gin.Context) {
	var req service.AdminRoleSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminRoleCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminRoleController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req service.AdminRoleSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminRoleUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminRoleController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := service.AdminRoleDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
