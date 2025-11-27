package models

import (
	"time"
)

// Volume 卷表
type Volume struct {
	GUID       string    `gorm:"column:guid;primaryKey;size:38" json:"guid"`
	ParentGUID string    `gorm:"column:parent_guid;size:38" json:"parentGuid"`
	Name       string    `gorm:"column:name;size:100;not null" json:"name"`
	Type1      int       `gorm:"column:type1;not null" json:"type1"` // 1:系统盘 2:游戏盘 3:虚拟盘
	Path1      string    `gorm:"column:path1;size:255" json:"path1"`
	Size1      int64     `gorm:"column:size1;default:0" json:"size1"` // 大小(字节)
	WorkStatus int       `gorm:"column:work_status;default:0" json:"workStatus"` // 0:正常 1:挂载 2:合并 3:超管 4:异常
	Boot       int8      `gorm:"column:boot;default:0" json:"boot"` // 是否启动卷 0/1
	ScopeGUID  string    `gorm:"column:scope_guid;size:38;not null" json:"scopeGuid"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updatedAt"`

	// 树形结构(非数据库字段)
	Children []*Volume `gorm:"-" json:"children,omitempty"`
}

// TableName 指定表名
func (Volume) TableName() string {
	return "volume"
}
