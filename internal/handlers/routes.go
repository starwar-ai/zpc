package handlers

import (
	"github.com/gin-gonic/gin"
)

// RegisterWorkstationRoutes 注册工作站相关路由
func RegisterWorkstationRoutes(r *gin.RouterGroup) {
	ws := r.Group("/workstation")
	{
		ws.POST("/initial", InitialWorkstation)
		ws.POST("/create", CreateWorkstation)
		ws.POST("/update", UpdateWorkstation)
		ws.POST("/remove", RemoveWorkstation)
		ws.POST("/query", QueryWorkstation)
		ws.POST("/queryPnp", QueryWorkstationPnp)
	}

	ctrl := r.Group("/workstationCtrl")
	{
		ctrl.POST("/shutdown", ShutdownWorkstation)
		ctrl.POST("/awake", AwakeWorkstation)
		ctrl.POST("/restart", RestartWorkstation)
		ctrl.POST("/forbid", ForbidWorkstation)
		ctrl.POST("/allow", AllowWorkstation)
		ctrl.POST("/startSuper", StartSuper)
		ctrl.POST("/stopSuper", StopSuper)
		ctrl.POST("/importMac", ImportMAC)
		ctrl.POST("/exportMac", ExportMAC)
	}
}

// RegisterVolumeRoutes 注册卷管理相关路由
func RegisterVolumeRoutes(r *gin.RouterGroup) {
	vol := r.Group("/volume")
	{
		vol.POST("/query", QueryVolume)
		vol.POST("/create", CreateVolume)
		vol.POST("/rename", RenameVolume)
		vol.POST("/remove", RemoveVolume)
		vol.POST("/merge", MergeVolume)
		vol.POST("/smartMerge", SmartMergeVolume)
		vol.POST("/mount", MountVolume)
		vol.POST("/unmount", UnmountVolume)
		vol.POST("/import", ImportVolume)
		vol.POST("/export", ExportVolume)
	}
}

// RegisterScopeRoutes 注册场所管理相关路由
func RegisterScopeRoutes(r *gin.RouterGroup) {
	scope := r.Group("/scope")
	{
		scope.POST("/create", CreateScope)
		scope.POST("/query", QueryScope)
		scope.POST("/update", UpdateScope)
		scope.POST("/remove", RemoveScope)
	}
}

// RegisterGroupRoutes 注册分组管理相关路由
func RegisterGroupRoutes(r *gin.RouterGroup) {
	group := r.Group("/group")
	{
		group.POST("/create", CreateGroup)
		group.POST("/query", QueryGroup)
		group.POST("/update", UpdateGroup)
		group.POST("/remove", RemoveGroup)
	}
}

// RegisterPNPRoutes 注册PNP管理相关路由
func RegisterPNPRoutes(r *gin.RouterGroup) {
	pnp := r.Group("/pnp")
	{
		pnp.POST("/localQuery", LocalQueryPNP)
		pnp.POST("/localUpdate", LocalUpdatePNP)
		pnp.POST("/localUpload", LocalUploadPNP)
	}
}

// RegisterHardwareRoutes 注册硬件管理相关路由
func RegisterHardwareRoutes(r *gin.RouterGroup) {
	hw := r.Group("/hardware")
	{
		hw.POST("/queryDisk", QueryDisk)
		hw.POST("/addDisk", AddDisk)
		hw.POST("/queryNetcard", QueryNetcard)
		hw.POST("/createL2Cache", CreateL2Cache)
	}
}

// RegisterSystemRoutes 注册系统管理相关路由
func RegisterSystemRoutes(r *gin.RouterGroup) {
	sys := r.Group("/system")
	{
		sys.POST("/status", GetSystemStatus)
		sys.POST("/config", GetSystemConfig)
		sys.POST("/dashboard", DashboardStats)
		sys.POST("/log/query", QueryOperationLog)
		sys.POST("/log/clear", ClearOperationLog)
	}
}
