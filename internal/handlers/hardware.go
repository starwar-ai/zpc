package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/service"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

var hwService = service.NewHardwareService()

// QueryDisk 查询磁盘信息
func QueryDisk(c *gin.Context) {
	// 查询系统磁盘信息
	disks, err := hwService.QueryDisks()
	if err != nil {
		common.InternalError(c, err)
		return
	}

	// 格式化磁盘信息以便显示
	var formattedDisks []gin.H
	for _, disk := range disks {
		formattedDisks = append(formattedDisks, gin.H{
			"name":      disk.Name,
			"path":      disk.Path,
			"size":      formatBytes(disk.Size),
			"available": formatBytes(disk.Available),
			"used":      formatBytes(disk.Used),
			"usedPct":   disk.UsedPct,
			"status":    disk.Status,
		})
	}

	common.Success(c, gin.H{
		"disks": formattedDisks,
	}, "查询磁盘成功")
}

// formatBytes 格式化字节数为可读格式
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// AddDisk 添加磁盘
func AddDisk(c *gin.Context) {
	var req struct {
		Path string `json:"path" binding:"required"` // 磁盘路径
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 添加磁盘到系统
	if err := hwService.AddDisk(req.Path); err != nil {
		common.Failed(c, "添加磁盘失败: "+err.Error(), nil)
		return
	}

	// 获取添加后的磁盘信息
	disks, err := hwService.QueryDisks()
	if err != nil {
		common.Success(c, gin.H{
			"path": req.Path,
		}, "添加磁盘成功")
		return
	}

	// 查找刚添加的磁盘信息
	for _, disk := range disks {
		if disk.Path == req.Path {
			common.Success(c, gin.H{
				"path":      disk.Path,
				"size":      formatBytes(disk.Size),
				"available": formatBytes(disk.Available),
				"status":    disk.Status,
			}, "添加磁盘成功")
			return
		}
	}

	common.Success(c, gin.H{
		"path": req.Path,
	}, "添加磁盘成功")
}

// QueryNetcard 查询网卡信息
func QueryNetcard(c *gin.Context) {
	// 查询系统网卡信息
	netcards, err := hwService.QueryNetcards()
	if err != nil {
		common.InternalError(c, err)
		return
	}

	// 格式化网卡信息
	var formattedNetcards []gin.H
	for _, nc := range netcards {
		// 默认取第一个IP地址用于显示
		ip := ""
		if len(nc.IPs) > 0 {
			ip = nc.IPs[0]
		}

		formattedNetcards = append(formattedNetcards, gin.H{
			"name":   nc.Name,
			"mac":    nc.MAC,
			"ip":     ip,
			"ips":    nc.IPs,
			"status": nc.Status,
			"mtu":    nc.MTU,
		})
	}

	common.Success(c, gin.H{
		"netcards": formattedNetcards,
	}, "查询网卡成功")
}

// CreateL2Cache 创建二级缓存
func CreateL2Cache(c *gin.Context) {
	var req struct {
		Path string `json:"path" binding:"required"` // 缓存路径
		Size int    `json:"size" binding:"required"` // 缓存大小(MB)
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证缓存大小
	if req.Size < 100 {
		common.Failed(c, "缓存大小至少需要100MB", nil)
		return
	}

	// 创建L2缓存
	if err := hwService.CreateL2Cache(req.Path, req.Size); err != nil {
		common.Failed(c, "创建二级缓存失败: "+err.Error(), nil)
		return
	}

	common.Success(c, gin.H{
		"path": req.Path,
		"size": fmt.Sprintf("%d MB", req.Size),
	}, "创建二级缓存成功")
}
