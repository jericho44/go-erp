package entity

import (
	"time"

	"gorm.io/gorm"
)

// AuditLog records all create/update/delete operations across all modules
type AuditLog struct {
	ID         uint64         `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	UUID       string         `gorm:"type:uuid;uniqueIndex;not null;column:uuid" json:"uuid"`
	CreatedAt  time.Time      `gorm:"column:created_at" json:"created_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;column:deleted_at" json:"-"`
	UserID     *uint64        `gorm:"index;column:user_id" json:"user_id,omitempty"`
	UserName   string         `gorm:"size:255;column:user_name" json:"user_name"`
	Action     string         `gorm:"size:50;not null;column:action;index" json:"action"`    // create, update, delete
	Module     string         `gorm:"size:100;not null;column:module;index" json:"module"`   // e.g. sales_order
	RecordUUID string         `gorm:"size:255;column:record_uuid;index" json:"record_uuid"`
	OldData    string         `gorm:"type:text;column:old_data" json:"old_data,omitempty"`
	NewData    string         `gorm:"type:text;column:new_data" json:"new_data,omitempty"`
	IPAddress  string         `gorm:"size:50;column:ip_address" json:"ip_address"`
	UserAgent  string         `gorm:"size:500;column:user_agent" json:"user_agent"`
}
