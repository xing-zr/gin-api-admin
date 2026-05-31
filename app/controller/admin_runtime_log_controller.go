package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/gin-api-admin/app/response"
	"github.com/xing-zr/gin-api-admin/app/service"
)

type AdminRuntimeLogController struct{}

func NewAdminRuntimeLogController() *AdminRuntimeLogController {
	return &AdminRuntimeLogController{}
}

// List GET /admin/runtime-logs?path= 相对 runtime 的路径，空为根
func (h *AdminRuntimeLogController) List(c *gin.Context) {
	path := c.Query("path")
	list, err := service.ListRuntime(path)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": list, "root": "runtime"})
}

// Content GET /admin/runtime-logs/content
// 无 mode：兼容旧版整文件或末尾 512KB
// mode=lines&startLine=&lineLimit= 从文件头按行分页
// mode=tail&lineLimit= 文件末尾若干行
// mode=tail_older&beforeByte=&lineLimit= 取 beforeByte 之前的最后若干行
// mode=bytes&byteOffset=&byteLimit= 按字节分页
func (h *AdminRuntimeLogController) Content(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		response.FailBadRequest(c, "path required")
		return
	}
	mode := c.Query("mode")
	if mode == "" {
		data, err := service.ReadRuntimeFileLegacy(path)
		if err != nil {
			response.FailServer(c, err.Error())
			return
		}
		response.OK(c, data)
		return
	}

	switch mode {
	case "lines":
		startLine, _ := strconv.Atoi(c.DefaultQuery("startLine", "0"))
		lineLimit, _ := strconv.Atoi(c.DefaultQuery("lineLimit", "200"))
		data, err := service.ReadRuntimeLines(path, startLine, lineLimit)
		if err != nil {
			response.FailServer(c, err.Error())
			return
		}
		response.OK(c, data)
	case "tail":
		lineLimit, _ := strconv.Atoi(c.DefaultQuery("lineLimit", "200"))
		data, err := service.ReadRuntimeTail(path, lineLimit)
		if err != nil {
			response.FailServer(c, err.Error())
			return
		}
		response.OK(c, data)
	case "tail_older":
		before, err := strconv.ParseInt(c.Query("beforeByte"), 10, 64)
		if err != nil || before <= 0 {
			response.FailBadRequest(c, "beforeByte required and must be > 0")
			return
		}
		lineLimit, _ := strconv.Atoi(c.DefaultQuery("lineLimit", "200"))
		data, err := service.ReadRuntimeTailOlder(path, before, lineLimit)
		if err != nil {
			response.FailServer(c, err.Error())
			return
		}
		response.OK(c, data)
	case "bytes":
		off, err := strconv.ParseInt(c.DefaultQuery("byteOffset", "0"), 10, 64)
		if err != nil {
			response.FailBadRequest(c, "invalid byteOffset")
			return
		}
		lim, _ := strconv.Atoi(c.DefaultQuery("byteLimit", "65536"))
		data, err := service.ReadRuntimeBytes(path, off, lim)
		if err != nil {
			response.FailServer(c, err.Error())
			return
		}
		response.OK(c, data)
	default:
		response.FailBadRequest(c, "invalid mode: use lines|tail|tail_older|bytes or omit for legacy")
	}
}
