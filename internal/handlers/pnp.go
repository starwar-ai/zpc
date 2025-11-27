package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/internal/service"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

var pnpService = service.NewPNPService()

// LocalQueryPNP 查询本地PNP驱动库
func LocalQueryPNP(c *gin.Context) {
	var req struct {
		Type string `json:"type"` // 驱动类型(显卡/声卡/网卡)
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		// 忽略绑定错误,允许查询所有驱动
	}

	pnps, err := pnpService.QueryPNP(req.Type)
	if err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, pnps, "查询PNP驱动成功")
}

// LocalUpdatePNP 更新PNP驱动
func LocalUpdatePNP(c *gin.Context) {
	var req struct {
		GUID     string `json:"guid" binding:"required"`
		FilePath string `json:"filePath" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := pnpService.UpdatePNP(req.GUID, req.FilePath); err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "更新PNP驱动成功")
}

// LocalUploadPNP 上传自定义驱动
func LocalUploadPNP(c *gin.Context) {
	var req struct {
		Type     string `json:"type" binding:"required"`     // 驱动类型
		Vendor   string `json:"vendor" binding:"required"`   // 厂商
		Model    string `json:"model" binding:"required"`    // 型号
		Version  string `json:"version" binding:"required"`  // 版本
		FilePath string `json:"filePath" binding:"required"` // 驱动文件路径
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	pnp := models.PNP{
		GUID:    common.GenerateGUID(),
		Type:    req.Type,
		Vendor:  req.Vendor,
		Model:   req.Model,
		Version: req.Version,
	}

	if err := pnpService.UploadPNP(&pnp, req.FilePath); err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, pnp, "上传PNP驱动成功")
}
