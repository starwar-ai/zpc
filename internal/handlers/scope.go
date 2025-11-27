package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// CreateScopeRequest 创建场所请求
type CreateScopeRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
}

// UpdateScopeRequest 更新场所请求
type UpdateScopeRequest struct {
	GUID    string `json:"guid" binding:"required"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
}

// RemoveScopeRequest 删除场所请求
type RemoveScopeRequest struct {
	GUID string `json:"guid" binding:"required"`
}

// QueryScopeRequest 查询场所请求
type QueryScopeRequest struct {
	GUID string `json:"guid"`
	Name string `json:"name"`
}

// CreateScope 创建场所
func CreateScope(c *gin.Context) {
	var req CreateScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查场所名称是否重复
	var count int64
	database.DB.Model(&models.Scope{}).Where("name = ?", req.Name).Count(&count)
	if count > 0 {
		common.Failed(c, "场所名称已存在", nil)
		return
	}

	// 创建场所对象
	scope := models.Scope{
		GUID:    common.GenerateGUID(),
		Name:    req.Name,
		Address: req.Address,
		Contact: req.Contact,
		Phone:   req.Phone,
	}

	// 保存到数据库
	if err := database.DB.Create(&scope).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, scope, "创建场所成功")
}

// UpdateScope 更新场所
func UpdateScope(c *gin.Context) {
	var req UpdateScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查找场所
	var scope models.Scope
	if err := database.DB.Where("guid = ?", req.GUID).First(&scope).Error; err != nil {
		common.Failed(c, "场所不存在", nil)
		return
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Name != "" {
		// 检查新名称是否与其他场所重复
		var count int64
		database.DB.Model(&models.Scope{}).Where("name = ? AND guid != ?", req.Name, req.GUID).Count(&count)
		if count > 0 {
			common.Failed(c, "场所名称已存在", nil)
			return
		}
		updates["name"] = req.Name
	}
	if req.Address != "" {
		updates["address"] = req.Address
	}
	if req.Contact != "" {
		updates["contact"] = req.Contact
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}

	// 保存
	if err := database.DB.Model(&scope).Updates(updates).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 重新加载
	database.DB.Where("guid = ?", req.GUID).First(&scope)

	common.Success(c, scope, "更新场所成功")
}

// RemoveScope 删除场所
func RemoveScope(c *gin.Context) {
	var req RemoveScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查场所下是否有工作站
	var wsCount int64
	database.DB.Model(&models.Workstation{}).Where("scope_guid = ?", req.GUID).Count(&wsCount)
	if wsCount > 0 {
		common.Failed(c, "该场所下还有工作站，无法删除", nil)
		return
	}

	// 检查场所下是否有分组
	var groupCount int64
	database.DB.Model(&models.Group{}).Where("scope_guid = ?", req.GUID).Count(&groupCount)
	if groupCount > 0 {
		common.Failed(c, "该场所下还有分组，无法删除", nil)
		return
	}

	// 检查场所下是否有卷
	var volCount int64
	database.DB.Model(&models.Volume{}).Where("scope_guid = ?", req.GUID).Count(&volCount)
	if volCount > 0 {
		common.Failed(c, "该场所下还有卷，无法删除", nil)
		return
	}

	// 删除场所
	result := database.DB.Where("guid = ?", req.GUID).Delete(&models.Scope{})
	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		common.Failed(c, "场所不存在", nil)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "删除场所成功")
}

// QueryScope 查询场所
func QueryScope(c *gin.Context) {
	var req QueryScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	var scopes []models.Scope
	query := database.DB

	// 根据GUID查询
	if req.GUID != "" {
		query = query.Where("guid = ?", req.GUID)
	}

	// 根据名称模糊查询
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}

	if err := query.Find(&scopes).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 获取每个场所的统计信息
	var scopeStats []gin.H
	for _, s := range scopes {
		var wsCount, volCount, groupCount int64
		database.DB.Model(&models.Workstation{}).Where("scope_guid = ?", s.GUID).Count(&wsCount)
		database.DB.Model(&models.Volume{}).Where("scope_guid = ?", s.GUID).Count(&volCount)
		database.DB.Model(&models.Group{}).Where("scope_guid = ?", s.GUID).Count(&groupCount)

		scopeStats = append(scopeStats, gin.H{
			"scope": s,
			"stats": gin.H{
				"workstations": wsCount,
				"volumes":      volCount,
				"groups":       groupCount,
			},
		})
	}

	common.Success(c, gin.H{
		"scopes": scopeStats,
		"total":  len(scopes),
	}, "查询场所成功")
}
