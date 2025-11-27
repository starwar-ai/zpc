package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/internal/service"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

var volumeService = service.NewVolumeService()

// QueryVolumeRequest 查询卷请求
type QueryVolumeRequest struct {
	ScopeGUID string `json:"scopeGuid" binding:"required"`
	Type1     *int   `json:"type1"` // 1:系统盘 2:游戏盘 3:虚拟盘
}

// CreateVolumeRequest 创建卷请求
type CreateVolumeRequest struct {
	ParentGUID string `json:"parentGuid"`
	Name       string `json:"name" binding:"required"`
	Type1      int    `json:"type1" binding:"required"`
	Path1      string `json:"path1"`
	ScopeGUID  string `json:"scopeGuid" binding:"required"`
}

// RenameVolumeRequest 重命名卷请求
type RenameVolumeRequest struct {
	GUID      string `json:"guid" binding:"required"`
	NewName   string `json:"newName" binding:"required"`
	ScopeGUID string `json:"scopeGuid" binding:"required"`
}

// RemoveVolumeRequest 删除卷请求
type RemoveVolumeRequest struct {
	GUID      string `json:"guid" binding:"required"`
	ScopeGUID string `json:"scopeGuid" binding:"required"`
}

// VolumeOperationRequest 卷操作请求(合并、挂载、卸载等)
type VolumeOperationRequest struct {
	GUID      string `json:"guid" binding:"required"`
	ScopeGUID string `json:"scopeGuid" binding:"required"`
}

// QueryVolume 查询卷(树形结构)
func QueryVolume(c *gin.Context) {
	var req QueryVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 使用卷服务获取树形结构
	tree, err := volumeService.GetVolumeTree(req.ScopeGUID, req.Type1)
	if err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, tree, "查询卷成功")
}

// CreateVolume 创建卷
func CreateVolume(c *gin.Context) {
	var req CreateVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证类型
	if req.Type1 < 1 || req.Type1 > 3 {
		common.BadRequest(c, "卷类型错误,必须为1(系统盘)、2(游戏盘)或3(虚拟盘)")
		return
	}

	// 如果有父卷,验证父卷是否存在
	if req.ParentGUID != "" {
		var count int64
		database.DB.Model(&models.Volume{}).Where("guid = ?", req.ParentGUID).Count(&count)
		if count == 0 {
			common.Failed(c, "父卷不存在", nil)
			return
		}
	}

	// 创建卷对象
	volume := models.Volume{
		GUID:       common.GenerateGUID(),
		ParentGUID: req.ParentGUID,
		Name:       req.Name,
		Type1:      req.Type1,
		ScopeGUID:  req.ScopeGUID,
		WorkStatus: 0, // 正常状态
		Boot:       0,
	}

	// 使用卷服务创建卷文件
	if err := volumeService.CreateVolume(&volume, req.Path1); err != nil {
		common.InternalError(c, err)
		return
	}

	// 保存到数据库
	if err := database.DB.Create(&volume).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, volume, "创建卷成功")
}

// RenameVolume 重命名卷
func RenameVolume(c *gin.Context) {
	var req RenameVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 更新卷名称
	result := database.DB.Model(&models.Volume{}).
		Where("guid = ? AND scope_guid = ?", req.GUID, req.ScopeGUID).
		Update("name", req.NewName)

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		common.Failed(c, "卷不存在", nil)
		return
	}

	common.Success(c, gin.H{
		"guid":    req.GUID,
		"newName": req.NewName,
	}, "重命名卷成功")
}

// RemoveVolume 删除卷
func RemoveVolume(c *gin.Context) {
	var req RemoveVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查卷是否正在使用
	var count int64
	database.DB.Model(&models.Workstation{}).Where("volume_guid1 = ?", req.GUID).Count(&count)
	if count > 0 {
		common.Failed(c, "卷正在被工作站使用,无法删除", nil)
		return
	}

	// 检查是否有子卷
	database.DB.Model(&models.Volume{}).Where("parent_guid = ?", req.GUID).Count(&count)
	if count > 0 {
		common.Failed(c, "卷存在子卷,无法删除", nil)
		return
	}

	// 删除卷
	result := database.DB.Where("guid = ? AND scope_guid = ?", req.GUID, req.ScopeGUID).
		Delete(&models.Volume{})

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "删除卷成功")
}

// MergeVolume 合并差分卷
func MergeVolume(c *gin.Context) {
	var req VolumeOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 使用卷服务执行合并
	if err := volumeService.MergeVolume(req.GUID); err != nil {
		common.Failed(c, err.Error(), nil)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "卷合并任务已启动")
}

// SmartMergeVolume 智能合并
func SmartMergeVolume(c *gin.Context) {
	var req VolumeOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// TODO: 实现智能合并逻辑
	// 根据使用情况自动选择合并策略

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "智能合并任务已启动")
}

// MountVolume 挂载卷
func MountVolume(c *gin.Context) {
	var req VolumeOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 使用卷服务挂载
	if err := volumeService.MountVolume(req.GUID); err != nil {
		common.Failed(c, err.Error(), nil)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "挂载卷成功")
}

// UnmountVolume 卸载卷
func UnmountVolume(c *gin.Context) {
	var req VolumeOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 使用卷服务卸载
	if err := volumeService.UnmountVolume(req.GUID); err != nil {
		common.Failed(c, err.Error(), nil)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "卸载卷成功")
}

// ImportVolume 导入外部卷
func ImportVolume(c *gin.Context) {
	var req struct {
		SourcePath string `json:"sourcePath" binding:"required"`
		Name       string `json:"name" binding:"required"`
		Type1      int    `json:"type1" binding:"required"`
		ScopeGUID  string `json:"scopeGuid" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 创建卷对象
	volume := models.Volume{
		GUID:       common.GenerateGUID(),
		Name:       req.Name,
		Type1:      req.Type1,
		ScopeGUID:  req.ScopeGUID,
		WorkStatus: 0,
		Boot:       0,
	}

	// 使用卷服务导入
	if err := volumeService.ImportVolume(req.SourcePath, &volume); err != nil {
		common.Failed(c, err.Error(), nil)
		return
	}

	// 保存到数据库
	if err := database.DB.Create(&volume).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, volume, "导入卷成功")
}

// ExportVolume 导出卷
func ExportVolume(c *gin.Context) {
	var req struct {
		GUID       string `json:"guid" binding:"required"`
		TargetPath string `json:"targetPath" binding:"required"`
		ScopeGUID  string `json:"scopeGuid" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 使用卷服务导出
	if err := volumeService.ExportVolume(req.GUID, req.TargetPath); err != nil {
		common.Failed(c, err.Error(), nil)
		return
	}

	common.Success(c, gin.H{
		"guid":       req.GUID,
		"targetPath": req.TargetPath,
	}, "导出卷成功")
}
