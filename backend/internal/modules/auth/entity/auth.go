package entity

import (
	"time"

	"gorm.io/gorm"
)

// BaseEntity contains standard auditing columns (Rule 45)
type BaseEntity struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	UUID      string         `gorm:"type:uuid;uniqueIndex;not null;column:uuid" json:"uuid"`
	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;column:deleted_at" json:"deleted_at,omitempty"`
	CreatedBy *uint64        `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy *uint64        `gorm:"column:updated_by" json:"updated_by,omitempty"`
	DeletedBy *uint64        `gorm:"column:deleted_by" json:"deleted_by,omitempty"`
}

// User represents application user (Rule 46)
type User struct {
	BaseEntity
	Name     string `gorm:"size:255;not null;column:name" json:"name"`
	Email    string `gorm:"size:255;uniqueIndex;not null;column:email" json:"email"`
	Password string `gorm:"size:255;not null;column:password" json:"-"`
	Status   string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Role represents security role (Rule 46)
type Role struct {
	BaseEntity
	Name        string `gorm:"size:100;uniqueIndex;not null;column:name" json:"name"`
	Description string `gorm:"size:255;column:description" json:"description"`
}

// Permission represents specific access permission (Rule 46)
type Permission struct {
	BaseEntity
	Name        string `gorm:"size:100;uniqueIndex;not null;column:name" json:"name"`
	Description string `gorm:"size:255;column:description" json:"description"`
}

// UserRole maps users to roles (Rule 46)
type UserRole struct {
	BaseEntity
	UserID uint64 `gorm:"not null;index;column:user_id" json:"user_id"`
	RoleID uint64 `gorm:"not null;index;column:role_id" json:"role_id"`
}

// RolePermission maps roles to permissions (Rule 46)
type RolePermission struct {
	BaseEntity
	RoleID       uint64 `gorm:"not null;index;column:role_id" json:"role_id"`
	PermissionID uint64 `gorm:"not null;index;column:permission_id" json:"permission_id"`
}

// UserPermission overrides user permissions directly (Rule 46)
type UserPermission struct {
	BaseEntity
	UserID       uint64 `gorm:"not null;index;column:user_id" json:"user_id"`
	PermissionID uint64 `gorm:"not null;index;column:permission_id" json:"permission_id"`
	IsAllowed    bool   `gorm:"default:true;column:is_allowed" json:"is_allowed"`
}
