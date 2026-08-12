package service

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/audit/entity"
	"go-boilerplate/internal/modules/audit/repository"
)

type AuditService interface {
	ListLogs(params helpers.PaginationParams, module, action string) ([]entity.AuditLog, int64, error)
	GetLog(uuid string) (*entity.AuditLog, error)
}

type auditServiceImpl struct {
	repo repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditServiceImpl{repo: repo}
}

func (s *auditServiceImpl) ListLogs(params helpers.PaginationParams, module, action string) ([]entity.AuditLog, int64, error) {
	return s.repo.ListLogs(params, module, action)
}

func (s *auditServiceImpl) GetLog(uuid string) (*entity.AuditLog, error) {
	return s.repo.GetLogByUUID(uuid)
}
