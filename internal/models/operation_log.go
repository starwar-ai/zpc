package models

import (
	"time"
)

// OperationLog 操作日志表
type OperationLog struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Method      string    `gorm:"column:method;size:10;not null" json:"method"`           // 请求方法 GET/POST等
	Path        string    `gorm:"column:path;size:255;not null" json:"path"`              // 请求路径
	Query       string    `gorm:"column:query;size:500" json:"query"`                     // 查询参数
	Body        string    `gorm:"column:body;type:text" json:"body"`                      // 请求体
	Status      int       `gorm:"column:status;not null" json:"status"`                   // 响应状态码
	Duration    int64     `gorm:"column:duration;not null" json:"duration"`               // 耗时(毫秒)
	IP          string    `gorm:"column:ip;size:50" json:"ip"`                            // 客户端IP
	UserAgent   string    `gorm:"column:user_agent;size:500" json:"userAgent"`            // User-Agent
	OperatorID  string    `gorm:"column:operator_id;size:38" json:"operatorId"`           // 操作人ID
	Module      string    `gorm:"column:module;size:50" json:"module"`                    // 模块名称
	Action      string    `gorm:"column:action;size:50" json:"action"`                    // 操作类型
	Description string    `gorm:"column:description;size:255" json:"description"`         // 操作描述
	ScopeGUID   string    `gorm:"column:scope_guid;size:38" json:"scopeGuid"`             // 场所GUID
	CreatedAt   time.Time `gorm:"column:created_at;index" json:"createdAt"`               // 创建时间
}

// TableName 指定表名
func (OperationLog) TableName() string {
	return "operation_log"
}

// ActionType 操作类型常量
const (
	ActionCreate  = "create"  // 创建
	ActionUpdate  = "update"  // 更新
	ActionDelete  = "delete"  // 删除
	ActionQuery   = "query"   // 查询
	ActionControl = "control" // 控制操作
	ActionExport  = "export"  // 导出
	ActionImport  = "import"  // 导入
)

// ModuleType 模块类型常量
const (
	ModuleWorkstation = "workstation" // 工作站管理
	ModuleVolume      = "volume"      // 卷管理
	ModuleScope       = "scope"       // 场所管理
	ModuleGroup       = "group"       // 分组管理
	ModulePNP         = "pnp"         // PNP驱动
	ModuleHardware    = "hardware"    // 硬件管理
	ModuleSystem      = "system"      // 系统管理
)

