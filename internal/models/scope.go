package models

import (
	"time"
)

// Scope 场所表
type Scope struct {
	GUID      string    `gorm:"column:guid;primaryKey;size:38" json:"guid"`
	Name      string    `gorm:"column:name;size:100;not null" json:"name"`
	Address   string    `gorm:"column:address;size:255" json:"address"`
	Contact   string    `gorm:"column:contact;size:50" json:"contact"`
	Phone     string    `gorm:"column:phone;size:20" json:"phone"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName 指定表名
func (Scope) TableName() string {
	return "scope"
}
