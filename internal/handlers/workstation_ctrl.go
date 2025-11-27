package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/internal/service"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

var volService = service.NewVolumeService()
var wolService = service.NewWOLService()
var wsCtrlService = service.NewWorkstationControlService()

// WorkstationCtrlRequest 工作站控制请求
type WorkstationCtrlRequest struct {
	GUIDs     []string `json:"guids" binding:"required"`
	ScopeGUID string   `json:"scopeGuid" binding:"required"`
}

// ImportMACRequest 导入MAC请求
type ImportMACRequest struct {
	ScopeGUID string   `json:"scopeGuid" binding:"required"`
	MACs      []string `json:"macs" binding:"required"` // MAC地址列表
	Prefix    string   `json:"prefix"` // 工作站名称前缀
}

// ShutdownWorkstation 关机
func ShutdownWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站信息
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	if len(workstations) == 0 {
		common.Failed(c, "未找到工作站", nil)
		return
	}

	// 批量发送关机命令
	successCount := 0
	failedCount := 0
	var errors []string
	var offlineList []string

	for _, ws := range workstations {
		// 检查工作站是否已禁用
		if ws.Forbid == 1 {
			errors = append(errors, ws.WorkstationName+": 工作站已被禁用")
			failedCount++
			continue
		}

		// 检查IP地址
		if ws.YourAddr == "" {
			errors = append(errors, ws.WorkstationName+": 未配置IP地址")
			failedCount++
			continue
		}

		// 验证工作站是否在线
		if !wsCtrlService.CheckOnline(ws.YourAddr) {
			offlineList = append(offlineList, ws.WorkstationName)
			// 离线工作站仍然尝试发送命令（可能刚好离线但仍能接收）
		}

		// 发送关机命令（强制关机，延迟10秒）
		if err := wsCtrlService.Shutdown(ws.YourAddr, false, 10); err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
			failedCount++
		} else {
			successCount++
			// 更新工作站状态为离线（关机后会离线）
			database.DB.Model(&ws).Update("online", 0)
		}
	}

	// 构造响应
	response := gin.H{
		"total":   len(workstations),
		"success": successCount,
		"failed":  failedCount,
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	if len(offlineList) > 0 {
		response["offline"] = offlineList
	}

	message := "关机命令已发送"
	if failedCount > 0 {
		message = fmt.Sprintf("关机命令已发送，成功%d个，失败%d个", successCount, failedCount)
	}

	common.Success(c, response, message)
}

// AwakeWorkstation Wake-on-LAN 唤醒
func AwakeWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站MAC地址
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	if len(workstations) == 0 {
		common.Failed(c, "未找到工作站", nil)
		return
	}

	// 使用WOL服务唤醒工作站
	successCount := 0
	failedCount := 0
	var errors []string

	for _, ws := range workstations {
		// 检查MAC地址是否有效
		if ws.MAC == "" {
			errors = append(errors, ws.WorkstationName+": 未配置MAC地址")
			failedCount++
			continue
		}

		// 发送魔术包
		if err := wolService.Wake(ws.MAC); err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
			failedCount++
		} else {
			successCount++
		}
	}

	// 构造响应
	response := gin.H{
		"total":   len(workstations),
		"success": successCount,
		"failed":  failedCount,
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	message := "唤醒命令已发送"
	if failedCount > 0 {
		message = fmt.Sprintf("唤醒命令已发送，成功%d个，失败%d个", successCount, failedCount)
	}

	common.Success(c, response, message)
}

// RestartWorkstation 重启
func RestartWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站信息
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	if len(workstations) == 0 {
		common.Failed(c, "未找到工作站", nil)
		return
	}

	// 批量发送重启命令
	successCount := 0
	failedCount := 0
	var errors []string
	var offlineList []string

	for _, ws := range workstations {
		// 检查工作站是否已禁用
		if ws.Forbid == 1 {
			errors = append(errors, ws.WorkstationName+": 工作站已被禁用")
			failedCount++
			continue
		}

		// 检查IP地址
		if ws.YourAddr == "" {
			errors = append(errors, ws.WorkstationName+": 未配置IP地址")
			failedCount++
			continue
		}

		// 验证工作站是否在线
		if !wsCtrlService.CheckOnline(ws.YourAddr) {
			offlineList = append(offlineList, ws.WorkstationName)
			errors = append(errors, ws.WorkstationName+": 工作站离线，无法重启")
			failedCount++
			continue
		}

		// 发送重启命令（延迟10秒）
		if err := wsCtrlService.Restart(ws.YourAddr, false, 10); err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
			failedCount++
		} else {
			successCount++
			// 重启过程中会短暂离线，不更新状态
		}
	}

	// 构造响应
	response := gin.H{
		"total":   len(workstations),
		"success": successCount,
		"failed":  failedCount,
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	if len(offlineList) > 0 {
		response["offline"] = offlineList
	}

	message := "重启命令已发送"
	if failedCount > 0 {
		message = fmt.Sprintf("重启命令已发送，成功%d个，失败%d个", successCount, failedCount)
	}

	common.Success(c, response, message)
}

// ForbidWorkstation 禁用工作站
func ForbidWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 更新禁用状态
	result := database.DB.Model(&models.Workstation{}).
		Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Update("forbid", 1)

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	common.Success(c, gin.H{
		"updated": result.RowsAffected,
	}, "禁用工作站成功")
}

// AllowWorkstation 启用工作站
func AllowWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 更新禁用状态
	result := database.DB.Model(&models.Workstation{}).
		Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Update("forbid", 0)

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	common.Success(c, gin.H{
		"updated": result.RowsAffected,
	}, "启用工作站成功")
}

// StartSuper 开启超级模式
func StartSuper(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站信息
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	if len(workstations) == 0 {
		common.Failed(c, "未找到工作站", nil)
		return
	}

	successCount := 0
	var errors []string

	for _, ws := range workstations {
		// 检查工作站是否已经在超级模式
		if ws.Super == 1 {
			errors = append(errors, ws.WorkstationName+": 已经在超级模式")
			continue
		}

		// 检查工作站是否有系统卷
		if ws.VolumeGUID1 == "" {
			errors = append(errors, ws.WorkstationName+": 未配置系统卷")
			continue
		}

		// 为该工作站的系统卷创建超级模式差分层
		superDiffGUID, err := volService.CreateSuperDiffLayer(ws.VolumeGUID1)
		if err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
			continue
		}

		// 更新工作站状态：使用超级差分层，开启超级模式
		database.DB.Model(&ws).Updates(map[string]interface{}{
			"super": 1,
			// 可以临时将volumeGuid1指向超级差分层
			// "volume_guid1": superDiffGUID,
		})

		// 存储超级差分层GUID供后续使用
		_ = superDiffGUID

		successCount++
	}

	common.Success(c, gin.H{
		"success": successCount,
		"failed":  len(errors),
		"errors":  errors,
	}, "开启超级模式完成")
}

// StopSuper 关闭超级模式
func StopSuper(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站信息
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ? AND scope_guid = ?", req.GUIDs, req.ScopeGUID).
		Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	if len(workstations) == 0 {
		common.Failed(c, "未找到工作站", nil)
		return
	}

	successCount := 0
	var errors []string

	for _, ws := range workstations {
		// 检查工作站是否在超级模式
		if ws.Super == 0 {
			errors = append(errors, ws.WorkstationName+": 未在超级模式")
			continue
		}

		// 查找该工作站的超级差分层
		var superDiff models.Volume
		if err := database.DB.Where("parent_guid = ? AND work_status = 3", ws.VolumeGUID1).
			First(&superDiff).Error; err != nil {
			errors = append(errors, ws.WorkstationName+": 未找到超级差分层")
			continue
		}

		// 合并超级差分层到基础卷
		if err := volService.MergeVolume(superDiff.GUID); err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
			continue
		}

		// 更新工作站状态
		database.DB.Model(&ws).Update("super", 0)

		successCount++
	}

	common.Success(c, gin.H{
		"success": successCount,
		"failed":  len(errors),
		"errors":  errors,
		"message": "超级模式关闭，差分层合并任务已启动",
	}, "关闭超级模式完成")
}

// ImportMAC 批量导入MAC地址
func ImportMAC(c *gin.Context) {
	var req ImportMACRequest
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

	successCount := 0
	failedCount := 0
	var errors []string

	// 批量导入
	for i, mac := range req.MACs {
		// 标准化MAC地址
		normalizedMAC := common.NormalizeMAC(mac)
		if !common.ValidateMAC(normalizedMAC) {
			failedCount++
			errors = append(errors, mac+": MAC地址格式错误")
			continue
		}

		// 检查是否已存在
		var count int64
		database.DB.Model(&models.Workstation{}).Where("mac = ?", normalizedMAC).Count(&count)
		if count > 0 {
			failedCount++
			errors = append(errors, mac+": MAC地址已存在")
			continue
		}

		// 创建工作站
		ws := models.Workstation{
			GUID:            common.GenerateGUID(),
			WorkstationName: req.Prefix + string(rune('A'+i)),
			MAC:             normalizedMAC,
			ScopeGUID:       req.ScopeGUID,
		}

		if err := database.DB.Create(&ws).Error; err != nil {
			failedCount++
			errors = append(errors, mac+": "+err.Error())
			continue
		}

		successCount++
	}

	common.Success(c, gin.H{
		"success": successCount,
		"failed":  failedCount,
		"errors":  errors,
	}, "导入MAC地址完成")
}

// ExportMAC 导出MAC表
func ExportMAC(c *gin.Context) {
	var req struct {
		ScopeGUID string `json:"scopeGuid" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查询所有工作站
	var workstations []models.Workstation
	if err := database.DB.Where("scope_guid = ?", req.ScopeGUID).Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 构造导出数据
	var macList []gin.H
	for _, ws := range workstations {
		macList = append(macList, gin.H{
			"name": ws.WorkstationName,
			"mac":  ws.MAC,
			"ip":   ws.YourAddr,
		})
	}

	common.Success(c, macList, "导出MAC表成功")
}
