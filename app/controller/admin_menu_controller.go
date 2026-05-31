package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminMenuController struct{}

func NewAdminMenuController() *AdminMenuController {
	return &AdminMenuController{}
}

func (h *AdminMenuController) Tree(c *gin.Context) {
	tree, err := service.AdminMenuTree()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, tree)
}

func (h *AdminMenuController) Flat(c *gin.Context) {
	list, err := service.AdminMenuFlatSorted()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminMenuController) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	m, err := service.AdminMenuGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, m)
}

func (h *AdminMenuController) Create(c *gin.Context) {
	var req service.AdminMenuSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminMenuCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminMenuController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req service.AdminMenuSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := service.AdminMenuUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminMenuController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := service.AdminMenuDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
