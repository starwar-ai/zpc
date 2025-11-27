package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// CreateGroupRequest 创建分组请求
type CreateGroupRequest struct {
	Name       string `json:"name" binding:"required"`
	ParentGUID string `json:"parentGuid"`
	ScopeGUID  string `json:"scopeGuid" binding:"required"`
	OrderNum   int    `json:"orderNum"`
}

// UpdateGroupRequest 更新分组请求
type UpdateGroupRequest struct {
	GUID       string `json:"guid" binding:"required"`
	Name       string `json:"name"`
	ParentGUID string `json:"parentGuid"`
	OrderNum   int    `json:"orderNum"`
}

// RemoveGroupRequest 删除分组请求
type RemoveGroupRequest struct {
	GUID      string `json:"guid" binding:"required"`
	ScopeGUID string `json:"scopeGuid" binding:"required"`
}

// QueryGroupRequest 查询分组请求
type QueryGroupRequest struct {
	ScopeGUID  string `json:"scopeGuid" binding:"required"`
	ParentGUID string `json:"parentGuid"`
}

// GroupTreeNode 分组树节点
type GroupTreeNode struct {
	GUID       string           `json:"guid"`
	Name       string           `json:"name"`
	ParentGUID string           `json:"parentGuid"`
	ScopeGUID  string           `json:"scopeGuid"`
	OrderNum   int              `json:"orderNum"`
	Children   []*GroupTreeNode `json:"children,omitempty"`
}

// CreateGroup 创建分组
func CreateGroup(c *gin.Context) {
	var req CreateGroupRequest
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

	// 如果有父分组，验证父分组是否存在
	if req.ParentGUID != "" {
		var count int64
		database.DB.Model(&models.Group{}).Where("guid = ?", req.ParentGUID).Count(&count)
		if count == 0 {
			common.Failed(c, "父分组不存在", nil)
			return
		}
	}

	// 检查同一父级下是否有同名分组
	var count int64
	database.DB.Model(&models.Group{}).
		Where("name = ? AND parent_guid = ? AND scope_guid = ?", req.Name, req.ParentGUID, req.ScopeGUID).
		Count(&count)
	if count > 0 {
		common.Failed(c, "同级下已存在同名分组", nil)
		return
	}

	// 创建分组对象
	group := models.Group{
		GUID:       common.GenerateGUID(),
		Name:       req.Name,
		ParentGUID: req.ParentGUID,
		ScopeGUID:  req.ScopeGUID,
		OrderNum:   req.OrderNum,
	}

	// 保存到数据库
	if err := database.DB.Create(&group).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	common.Success(c, group, "创建分组成功")
}

// UpdateGroup 更新分组
func UpdateGroup(c *gin.Context) {
	var req UpdateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查找分组
	var group models.Group
	if err := database.DB.Where("guid = ?", req.GUID).First(&group).Error; err != nil {
		common.Failed(c, "分组不存在", nil)
		return
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.ParentGUID != "" {
		// 验证父分组是否存在
		var count int64
		database.DB.Model(&models.Group{}).Where("guid = ?", req.ParentGUID).Count(&count)
		if count == 0 {
			common.Failed(c, "父分组不存在", nil)
			return
		}
		// 检查是否形成循环引用
		if req.ParentGUID == req.GUID {
			common.Failed(c, "不能将自己设为父分组", nil)
			return
		}
		updates["parent_guid"] = req.ParentGUID
	}
	if req.OrderNum > 0 {
		updates["order_num"] = req.OrderNum
	}

	// 保存
	if err := database.DB.Model(&group).Updates(updates).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 重新加载
	database.DB.Where("guid = ?", req.GUID).First(&group)

	common.Success(c, group, "更新分组成功")
}

// RemoveGroup 删除分组
func RemoveGroup(c *gin.Context) {
	var req RemoveGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查是否有子分组
	var childCount int64
	database.DB.Model(&models.Group{}).Where("parent_guid = ?", req.GUID).Count(&childCount)
	if childCount > 0 {
		common.Failed(c, "该分组下还有子分组，无法删除", nil)
		return
	}

	// 检查是否有工作站使用该分组
	var wsCount int64
	database.DB.Model(&models.Workstation{}).Where("group_guid = ?", req.GUID).Count(&wsCount)
	if wsCount > 0 {
		common.Failed(c, "该分组下还有工作站，无法删除", nil)
		return
	}

	// 删除分组
	result := database.DB.Where("guid = ? AND scope_guid = ?", req.GUID, req.ScopeGUID).
		Delete(&models.Group{})

	if result.Error != nil {
		common.InternalError(c, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		common.Failed(c, "分组不存在", nil)
		return
	}

	common.Success(c, gin.H{
		"guid": req.GUID,
	}, "删除分组成功")
}

// QueryGroup 查询分组（树形结构）
func QueryGroup(c *gin.Context) {
	var req QueryGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查询所有分组
	var groups []models.Group
	query := database.DB.Where("scope_guid = ?", req.ScopeGUID).Order("order_num ASC")

	if err := query.Find(&groups).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 构建树形结构
	tree := buildGroupTree(groups)

	// 统计每个分组下的工作站数量
	groupStats := make(map[string]int64)
	for _, g := range groups {
		var count int64
		database.DB.Model(&models.Workstation{}).Where("group_guid = ?", g.GUID).Count(&count)
		groupStats[g.GUID] = count
	}

	common.Success(c, gin.H{
		"groups":     tree,
		"groupStats": groupStats,
		"total":      len(groups),
	}, "查询分组成功")
}

// buildGroupTree 构建分组树形结构
func buildGroupTree(groups []models.Group) []*GroupTreeNode {
	// 创建映射表
	groupMap := make(map[string]*GroupTreeNode)
	for _, g := range groups {
		groupMap[g.GUID] = &GroupTreeNode{
			GUID:       g.GUID,
			Name:       g.Name,
			ParentGUID: g.ParentGUID,
			ScopeGUID:  g.ScopeGUID,
			OrderNum:   g.OrderNum,
			Children:   []*GroupTreeNode{},
		}
	}

	// 构建树
	var roots []*GroupTreeNode
	for _, g := range groups {
		node := groupMap[g.GUID]
		if g.ParentGUID == "" {
			// 根节点
			roots = append(roots, node)
		} else {
			// 子节点
			if parent, ok := groupMap[g.ParentGUID]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				// 父节点不存在，作为根节点
				roots = append(roots, node)
			}
		}
	}

	return roots
}

