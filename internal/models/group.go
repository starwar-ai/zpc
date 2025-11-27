package models

import (
	"time"
)

// Group 分组表
type Group struct {
	GUID       string    `gorm:"column:guid;primaryKey;size:38" json:"guid"`
	Name       string    `gorm:"column:name;size:100;not null" json:"name"`
	ParentGUID string    `gorm:"column:parent_guid;size:38" json:"parentGuid"`
	ScopeGUID  string    `gorm:"column:scope_guid;size:38;not null" json:"scopeGuid"`
	OrderNum   int       `gorm:"column:order_num;default:0" json:"orderNum"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName 指定表名
func (Group) TableName() string {
	return "group"
}
