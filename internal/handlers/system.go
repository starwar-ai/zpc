package handlers

import (
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// 系统启动时间
var startTime = time.Now()

// GetSystemStatus 获取系统状态
func GetSystemStatus(c *gin.Context) {
	// 获取内存统计
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// 统计各模块数据
	var workstationCount, onlineCount, volumeCount, scopeCount, groupCount, pnpCount int64
	database.DB.Model(&models.Workstation{}).Count(&workstationCount)
	database.DB.Model(&models.Workstation{}).Where("online = 1").Count(&onlineCount)
	database.DB.Model(&models.Volume{}).Count(&volumeCount)
	database.DB.Model(&models.Scope{}).Count(&scopeCount)
	database.DB.Model(&models.Group{}).Count(&groupCount)
	database.DB.Model(&models.PNP{}).Count(&pnpCount)

	// 计算运行时长
	uptime := time.Since(startTime)

	common.Success(c, gin.H{
		"version": "2.0.0",
		"role":    config.GlobalConfig.Cluster.Role,
		"uptime":  uptime.String(),
		"startAt": startTime.Format("2006-01-02 15:04:05"),
		"system": gin.H{
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
			"cpuNum":     runtime.NumCPU(),
			"goroutines": runtime.NumGoroutine(),
		},
		"memory": gin.H{
			"alloc":      memStats.Alloc / 1024 / 1024,      // MB
			"totalAlloc": memStats.TotalAlloc / 1024 / 1024, // MB
			"sys":        memStats.Sys / 1024 / 1024,        // MB
			"numGC":      memStats.NumGC,
		},
		"database": gin.H{
			"type": config.GlobalConfig.Database.Type,
		},
		"statistics": gin.H{
			"workstations": workstationCount,
			"online":       onlineCount,
			"offline":      workstationCount - onlineCount,
			"volumes":      volumeCount,
			"scopes":       scopeCount,
			"groups":       groupCount,
			"pnps":         pnpCount,
		},
	}, "获取系统状态成功")
}

// GetSystemConfig 获取系统配置
func GetSystemConfig(c *gin.Context) {
	// 返回可公开的配置信息（隐藏敏感信息如密码）
	common.Success(c, gin.H{
		"server": gin.H{
			"host": config.GlobalConfig.Server.Host,
			"port": config.GlobalConfig.Server.Port,
			"mode": config.GlobalConfig.Server.Mode,
		},
		"database": gin.H{
			"type": config.GlobalConfig.Database.Type,
		},
		"cluster": gin.H{
			"role":       config.GlobalConfig.Cluster.Role,
			"leaderAddr": config.GlobalConfig.Cluster.LeaderAddr,
			"syncPort":   config.GlobalConfig.Cluster.SyncPort,
		},
	}, "获取系统配置成功")
}

// QueryOperationLogRequest 查询操作日志请求
type QueryOperationLogRequest struct {
	Module    string `json:"module"`    // 模块
	Action    string `json:"action"`    // 操作类型
	IP        string `json:"ip"`        // IP地址
	StartTime string `json:"startTime"` // 开始时间
	EndTime   string `json:"endTime"`   // 结束时间
	Page      int    `json:"page"`
	PageSize  int    `json:"pageSize"`
}

// QueryOperationLog 查询操作日志
func QueryOperationLog(c *gin.Context) {
	var req QueryOperationLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 设置默认分页
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	query := database.DB.Model(&models.OperationLog{})

	// 构建查询条件
	if req.Module != "" {
		query = query.Where("module = ?", req.Module)
	}
	if req.Action != "" {
		query = query.Where("action = ?", req.Action)
	}
	if req.IP != "" {
		query = query.Where("ip = ?", req.IP)
	}
	if req.StartTime != "" {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if req.EndTime != "" {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 统计总数
	var total int64
	query.Count(&total)

	// 分页查询
	var logs []models.OperationLog
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&logs).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, gin.H{
		"logs": logs,
		"pageInfo": gin.H{
			"page":     req.Page,
			"pageSize": req.PageSize,
			"total":    total,
		},
	}, "查询操作日志成功")
}

// ClearOperationLogRequest 清理操作日志请求
type ClearOperationLogRequest struct {
	BeforeDate string `json:"beforeDate" binding:"required"` // 清理此日期之前的日志
}

// ClearOperationLog 清理操作日志
func ClearOperationLog(c *gin.Context) {
	var req ClearOperationLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 解析日期
	beforeTime, err := time.Parse("2006-01-02", req.BeforeDate)
	if err != nil {
		common.BadRequest(c, "日期格式错误，应为 YYYY-MM-DD")
		return
	}

	// 删除指定日期之前的日志
	result := database.DB.Where("created_at < ?", beforeTime).Delete(&models.OperationLog{})
	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	common.Success(c, gin.H{
		"deleted":    result.RowsAffected,
		"beforeDate": req.BeforeDate,
	}, "清理操作日志成功")
}

// DashboardStats 仪表盘统计
func DashboardStats(c *gin.Context) {
	var req struct {
		ScopeGUID string `json:"scopeGuid"`
	}
	c.ShouldBindJSON(&req)

	// 统计工作站
	wsQuery := database.DB.Model(&models.Workstation{})
	if req.ScopeGUID != "" {
		wsQuery = wsQuery.Where("scope_guid = ?", req.ScopeGUID)
	}

	var totalWs, onlineWs, offlineWs, forbidWs, superWs int64
	wsQuery.Count(&totalWs)
	wsQuery.Where("online = 1").Count(&onlineWs)
	wsQuery.Where("online = 0").Count(&offlineWs)

	database.DB.Model(&models.Workstation{}).Where("forbid = 1").Count(&forbidWs)
	database.DB.Model(&models.Workstation{}).Where("super = 1").Count(&superWs)

	// 统计卷
	volQuery := database.DB.Model(&models.Volume{})
	if req.ScopeGUID != "" {
		volQuery = volQuery.Where("scope_guid = ?", req.ScopeGUID)
	}
	var totalVol, sysVol, gameVol, virtualVol int64
	volQuery.Count(&totalVol)
	database.DB.Model(&models.Volume{}).Where("type1 = 1").Count(&sysVol)
	database.DB.Model(&models.Volume{}).Where("type1 = 2").Count(&gameVol)
	database.DB.Model(&models.Volume{}).Where("type1 = 3").Count(&virtualVol)

	// 统计分组
	var totalGroup int64
	groupQuery := database.DB.Model(&models.Group{})
	if req.ScopeGUID != "" {
		groupQuery = groupQuery.Where("scope_guid = ?", req.ScopeGUID)
	}
	groupQuery.Count(&totalGroup)

	// 统计场所
	var totalScope int64
	database.DB.Model(&models.Scope{}).Count(&totalScope)

	common.Success(c, gin.H{
		"workstation": gin.H{
			"total":   totalWs,
			"online":  onlineWs,
			"offline": offlineWs,
			"forbid":  forbidWs,
			"super":   superWs,
		},
		"volume": gin.H{
			"total":   totalVol,
			"system":  sysVol,
			"game":    gameVol,
			"virtual": virtualVol,
		},
		"group": totalGroup,
		"scope": totalScope,
	}, "获取仪表盘统计成功")
}

