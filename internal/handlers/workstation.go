package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// InitialWorkstationRequest 初始化工作站请求
type InitialWorkstationRequest struct {
	ScopeGUID string `json:"scopeGuid" binding:"required"`
	Count     int    `json:"count" binding:"required"` // 初始化数量
}

// CreateWorkstationRequest 创建工作站请求
type CreateWorkstationRequest struct {
	WorkstationName string              `json:"workstationName" binding:"required"`
	MAC             string              `json:"mac" binding:"required"`
	YourAddr        string              `json:"yourAddr"`
	GroupGUID       string              `json:"groupGuid"`
	ScopeGUID       string              `json:"scopeGuid" binding:"required"`
	PXE             models.PXEConfig    `json:"pxe"`
	BootKit         models.BootKit      `json:"bootKit"`
	CacheConfig     models.CacheConfig  `json:"cacheConfig"`
	ResConfig       models.ResConfig    `json:"resConfig"`
}

// UpdateWorkstationRequest 更新工作站请求
type UpdateWorkstationRequest struct {
	GUID            string              `json:"guid" binding:"required"`
	WorkstationName string              `json:"workstationName"`
	YourAddr        string              `json:"yourAddr"`
	GroupGUID       string              `json:"groupGuid"`
	PXE             models.PXEConfig    `json:"pxe"`
	BootKit         models.BootKit      `json:"bootKit"`
	CacheConfig     models.CacheConfig  `json:"cacheConfig"`
	ResConfig       models.ResConfig    `json:"resConfig"`
}

// RemoveWorkstationRequest 删除工作站请求
type RemoveWorkstationRequest struct {
	GUIDs     []string `json:"guids" binding:"required"`
	ScopeGUID string   `json:"scopeGuid" binding:"required"`
}

// QueryWorkstationRequest 查询工作站请求
type QueryWorkstationRequest struct {
	ScopeGUID string `json:"scopeGuid"`
	GroupGUID string `json:"groupGuid"`
	Online    *int8  `json:"online"`    // 在线状态 0/1
	Page      int    `json:"page"`      // 页码
	PageSize  int    `json:"pageSize"`  // 每页数量
}

// InitialWorkstation 批量初始化工作站资源
func InitialWorkstation(c *gin.Context) {
	var req InitialWorkstationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证场所是否存在
	var scope models.Scope
	if err := database.DB.Where("guid = ?", req.ScopeGUID).First(&scope).Error; err != nil {
		common.Failed(c, "场所不存在", nil)
		return
	}

	// TODO: 实现批量初始化逻辑
	// 这里可以预创建一些资源,如默认分组、默认卷等

	common.Success(c, gin.H{
		"scopeGuid": req.ScopeGUID,
		"count":     req.Count,
	}, "初始化工作站资源成功")
}

// CreateWorkstation 创建工作站
func CreateWorkstation(c *gin.Context) {
	var req CreateWorkstationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证MAC地址格式
	normalizedMAC := common.NormalizeMAC(req.MAC)
	if !common.ValidateMAC(normalizedMAC) {
		common.BadRequest(c, "MAC地址格式错误")
		return
	}

	// 检查MAC地址是否已存在
	var count int64
	database.DB.Model(&models.Workstation{}).Where("mac = ?", normalizedMAC).Count(&count)
	if count > 0 {
		common.Failed(c, "MAC地址已存在", nil)
		return
	}

	// 创建工作站对象
	ws := models.Workstation{
		GUID:            common.GenerateGUID(),
		WorkstationName: req.WorkstationName,
		MAC:             normalizedMAC,
		YourAddr:        req.YourAddr,
		GroupGUID:       req.GroupGUID,
		ScopeGUID:       req.ScopeGUID,
		PXEConfig:       req.PXE,
		BootKit:         req.BootKit,
		CacheConfig:     req.CacheConfig,
		ResConfig:       req.ResConfig,
		Online:          0,
		Super:           0,
		Forbid:          0,
		Virtual:         0,
	}

	// 保存到数据库
	if err := database.DB.Create(&ws).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, ws, "创建工作站成功")
}

// UpdateWorkstation 更新工作站
func UpdateWorkstation(c *gin.Context) {
	var req UpdateWorkstationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查找工作站
	var ws models.Workstation
	if err := database.DB.Where("guid = ?", req.GUID).First(&ws).Error; err != nil {
		common.Failed(c, "工作站不存在", nil)
		return
	}

	// 更新字段
	if req.WorkstationName != "" {
		ws.WorkstationName = req.WorkstationName
	}
	if req.YourAddr != "" {
		ws.YourAddr = req.YourAddr
	}
	if req.GroupGUID != "" {
		ws.GroupGUID = req.GroupGUID
	}

	// 更新配置
	ws.PXEConfig = req.PXE
	ws.BootKit = req.BootKit
	ws.CacheConfig = req.CacheConfig
	ws.ResConfig = req.ResConfig

	// 保存
	if err := database.DB.Save(&ws).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, ws, "更新工作站成功")
}

// RemoveWorkstation 删除工作站
func RemoveWorkstation(c *gin.Context) {
	var req RemoveWorkstationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 批量删除
	result := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Delete(&models.Workstation{})

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	common.Success(c, gin.H{
		"deleted": result.RowsAffected,
	}, "删除工作站成功")
}

// QueryWorkstation 查询工作站
func QueryWorkstation(c *gin.Context) {
	var req QueryWorkstationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	query := database.DB.Model(&models.Workstation{})

	// 构建查询条件
	if req.ScopeGUID != "" {
		query = query.Where("scope_guid = ?", req.ScopeGUID)
	}
	if req.GroupGUID != "" {
		query = query.Where("group_guid = ?", req.GroupGUID)
	}
	if req.Online != nil {
		query = query.Where("online = ?", *req.Online)
	}

	// 统计总数
	var total int64
	query.Count(&total)

	// 分页查询
	var workstations []models.Workstation
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 统计在线/离线数量
	var onlineCount, offlineCount int64
	database.DB.Model(&models.Workstation{}).Where("online = 1").Count(&onlineCount)
	database.DB.Model(&models.Workstation{}).Where("online = 0").Count(&offlineCount)

	common.Success(c, gin.H{
		"workstations": workstations,
		"workstationCount": gin.H{
			"total":   total,
			"online":  onlineCount,
			"offline": offlineCount,
		},
		"pageInfo": gin.H{
			"page":     req.Page,
			"pageSize": req.PageSize,
			"total":    total,
		},
	}, "查询工作站成功")
}

// QueryWorkstationPnp 查询工作站PNP应用状态
func QueryWorkstationPnp(c *gin.Context) {
	// TODO: 实现PNP状态查询逻辑
	common.Success(c, gin.H{}, "查询PNP状态成功")
}
