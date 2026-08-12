package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/audit/entity"

	"gorm.io/gorm"
)

type AuditRepository interface {
	CreateLog(log *entity.AuditLog) error
	GetLogByUUID(uuid string) (*entity.AuditLog, error)
	ListLogs(params helpers.PaginationParams, module, action string) ([]entity.AuditLog, int64, error)
}

type auditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) CreateLog(log *entity.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *auditRepository) GetLogByUUID(uuid string) (*entity.AuditLog, error) {
	var log entity.AuditLog
	err := r.db.Where("uuid = ?", uuid).First(&log).Error
	return &log, err
}

func (r *auditRepository) ListLogs(params helpers.PaginationParams, module, action string) ([]entity.AuditLog, int64, error) {
	var logs []entity.AuditLog
	var total int64

	query := r.db.Model(&entity.AuditLog{}).Where("deleted_at IS NULL")
	if module != "" {
		query = query.Where("module = ?", module)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("user_name LIKE ? OR record_uuid LIKE ?", p, p)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	err := query.Order("created_at DESC").Offset(offset).Limit(params.Limit).Find(&logs).Error
	return logs, total, err
}
