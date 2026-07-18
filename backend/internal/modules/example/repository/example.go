package repository

import (
	"fmt"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/example/entity"

	"gorm.io/gorm"
)

type ExampleRepository interface {
	Create(example *entity.Example) error
	GetByUUID(uuid string) (*entity.Example, error)
	List(params helpers.PaginationParams) ([]entity.Example, int64, error)
	Update(example *entity.Example) error
	Delete(example *entity.Example) error
}

type exampleRepository struct {
	db *gorm.DB
}

func NewExampleRepository(db *gorm.DB) ExampleRepository {
	return &exampleRepository{db: db}
}

func (r *exampleRepository) Create(example *entity.Example) error {
	return r.db.Create(example).Error
}

func (r *exampleRepository) GetByUUID(uuid string) (*entity.Example, error) {
	var example entity.Example
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&example).Error
	if err != nil {
		return nil, err
	}
	return &example, nil
}

func (r *exampleRepository) List(params helpers.PaginationParams) ([]entity.Example, int64, error) {
	var examples []entity.Example
	var total int64

	query := r.db.Model(&entity.Example{}).Where("deleted_at IS NULL")

	// Apply search (Rule 122)
	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", searchPattern, searchPattern)
	}

	// Apply filter by status (Rule 122)
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	// Count total records (Rule 116/117)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting (Rule 122/123)
	sortField := "created_at"
	if params.Sort != "" {
		// Basic SQL injection prevention for field name
		allowedSortFields := map[string]bool{
			"id":         true,
			"title":      true,
			"status":     true,
			"created_at": true,
			"updated_at": true,
		}
		if allowedSortFields[params.Sort] {
			sortField = params.Sort
		}
	}

	sortOrder := "desc"
	if params.Order == "asc" || params.Order == "desc" {
		sortOrder = params.Order
	}

	query = query.Order(fmt.Sprintf("%s %s", sortField, sortOrder))

	// Apply pagination offset/limit (Rule 127)
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&examples).Error
	if err != nil {
		return nil, 0, err
	}

	return examples, total, nil
}

func (r *exampleRepository) Update(example *entity.Example) error {
	return r.db.Save(example).Error
}

func (r *exampleRepository) Delete(example *entity.Example) error {
	// GORM automatically handles soft delete if DeletedAt field is set (Rule 64)
	return r.db.Delete(example).Error
}
