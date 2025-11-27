package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// PXEConfig PXE配置
type PXEConfig struct {
	SubnetMask string `json:"subnetMask"`
	GateRouter string `json:"gateRouter"`
	DNS0       string `json:"dns0"`
	DNS1       string `json:"dns1"`
}

// Scan 实现sql.Scanner接口
func (p *PXEConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, p)
}

// Value 实现driver.Valuer接口
func (p PXEConfig) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// BootKit 启动配置
type BootKit struct {
	VolumeGUID1 string `json:"volumeGuid1"` // 系统镜像GUID
	InfoGUID    string `json:"infoGuid"`    // 信息盘GUID
	DataGUID    string `json:"dataGuid"`    // 数据盘GUID
}

// Scan 实现sql.Scanner接口
func (b *BootKit) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, b)
}

// Value 实现driver.Valuer接口
func (b BootKit) Value() (driver.Value, error) {
	return json.Marshal(b)
}

// CacheConfig 缓存配置
type CacheConfig struct {
	CacheEnable int `json:"cacheEnable"` // 是否启用缓存 0/1
	CacheSize   int `json:"cacheSize"`   // 缓存大小(MB)
}

// Scan 实现sql.Scanner接口
func (c *CacheConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

// Value 实现driver.Valuer接口
func (c CacheConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// ResConfig 分辨率配置
type ResConfig struct {
	Width   int `json:"width"`   // 宽度
	Height  int `json:"height"`  // 高度
	Refresh int `json:"refresh"` // 刷新率
}

// Scan 实现sql.Scanner接口
func (r *ResConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, r)
}

// Value 实现driver.Valuer接口
func (r ResConfig) Value() (driver.Value, error) {
	return json.Marshal(r)
}

// Workstation 工作站表
type Workstation struct {
	GUID            string      `gorm:"column:guid;primaryKey;size:38" json:"guid"`
	WorkstationName string      `gorm:"column:workstation_name;size:100;not null" json:"workstationName"`
	MAC             string      `gorm:"column:mac;size:17;uniqueIndex;not null" json:"mac"` // MAC地址
	YourAddr        string      `gorm:"column:your_addr;size:15" json:"yourAddr"` // IP地址
	ScopeGUID       string      `gorm:"column:scope_guid;size:38;not null" json:"scopeGuid"`
	GroupGUID       string      `gorm:"column:group_guid;size:38" json:"groupGuid"`
	VolumeGUID1     string      `gorm:"column:volume_guid1;size:38" json:"volumeGuid1"` // 系统镜像外键
	Online          int8        `gorm:"column:online;default:0" json:"online"` // 在线状态 0/1
	Super           int8        `gorm:"column:super;default:0" json:"super"` // 超级模式 0/1
	Forbid          int8        `gorm:"column:forbid;default:0" json:"forbid"` // 禁用状态 0/1
	Virtual         int8        `gorm:"column:virtual;default:0" json:"virtual"` // 虚拟机 0/1
	PXEConfig       PXEConfig   `gorm:"column:pxe_config;type:json" json:"pxe"`
	BootKit         BootKit     `gorm:"column:boot_kit;type:json" json:"bootKit"`
	CacheConfig     CacheConfig `gorm:"column:cache_config;type:json" json:"cacheConfig"`
	ResConfig       ResConfig   `gorm:"column:res_config;type:json" json:"resConfig"`
	CreatedAt       time.Time   `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       time.Time   `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName 指定表名
func (Workstation) TableName() string {
	return "workstation"
}
