package models

import (
	"time"
)

// PNP 驱动表
type PNP struct {
	GUID       string    `gorm:"column:guid;primaryKey;size:38" json:"guid"`
	Type       string    `gorm:"column:type;size:50;not null" json:"type"` // 驱动类型(显卡/声卡/网卡)
	Vendor     string    `gorm:"column:vendor;size:100" json:"vendor"` // 厂商
	Model      string    `gorm:"column:model;size:100" json:"model"` // 型号
	Version    string    `gorm:"column:version;size:50" json:"version"` // 版本
	FilePath   string    `gorm:"column:file_path;size:255" json:"filePath"` // 驱动文件路径
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"` // 更新时间
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName 指定表名
func (PNP) TableName() string {
	return "pnp"
}
