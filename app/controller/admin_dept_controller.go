package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminDeptController struct{}

func NewAdminDeptController() *AdminDeptController {
	return &AdminDeptController{}
}

func (h *AdminDeptController) Tree(c *gin.Context) {
	tree, err := service.AdminDeptTreeList()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, tree)
}

func (h *AdminDeptController) All(c *gin.Context) {
	list, err := service.AdminDeptAll()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminDeptController) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	d, err := service.AdminDeptGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, d)
}

func (h *AdminDeptController) Create(c *gin.Context) {
	var req service.AdminDeptSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminDeptCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminDeptController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req service.AdminDeptSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminDeptUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminDeptController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := service.AdminDeptDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
