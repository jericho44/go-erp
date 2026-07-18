package service

import (
	"errors"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/example/dto"
	"go-boilerplate/internal/modules/example/entity"
	"go-boilerplate/internal/modules/example/repository"

	"gorm.io/gorm"
)

type ExampleService interface {
	Create(req dto.CreateExampleRequest, createdByID *uint64) (*dto.ExampleResponse, error)
	GetByUUID(uuid string) (*dto.ExampleResponse, error)
	List(params helpers.PaginationParams) ([]dto.ExampleResponse, int64, error)
	Update(uuid string, req dto.UpdateExampleRequest, updatedByID *uint64) (*dto.ExampleResponse, error)
	Delete(uuid string, deletedByID *uint64) error
}

type exampleService struct {
	repo repository.ExampleRepository
}

func NewExampleService(repo repository.ExampleRepository) ExampleService {
	return &exampleService{repo: repo}
}

func (s *exampleService) Create(req dto.CreateExampleRequest, createdByID *uint64) (*dto.ExampleResponse, error) {
	status := req.Status
	if status == "" {
		status = "active"
	}

	example := &entity.Example{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
	}

	example.UUID = helpers.GenerateUUID() // Rule 44
	example.CreatedBy = createdByID       // Rule 65 (Audit)

	if err := s.repo.Create(example); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create example record", err)
	}

	return &dto.ExampleResponse{
		UUID:        example.UUID,
		Title:       example.Title,
		Description: example.Description,
		Status:      example.Status,
		CreatedAt:   example.CreatedAt,
		UpdatedAt:   example.UpdatedAt,
	}, nil
}

func (s *exampleService) GetByUUID(uuid string) (*dto.ExampleResponse, error) {
	example, err := s.repo.GetByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Example record not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}

	return &dto.ExampleResponse{
		UUID:        example.UUID,
		Title:       example.Title,
		Description: example.Description,
		Status:      example.Status,
		CreatedAt:   example.CreatedAt,
		UpdatedAt:   example.UpdatedAt,
	}, nil
}

func (s *exampleService) List(params helpers.PaginationParams) ([]dto.ExampleResponse, int64, error) {
	records, total, err := s.repo.List(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Failed to retrieve examples", err)
	}

	responses := make([]dto.ExampleResponse, len(records))
	for i, r := range records {
		responses[i] = dto.ExampleResponse{
			UUID:        r.UUID,
			Title:       r.Title,
			Description: r.Description,
			Status:      r.Status,
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
		}
	}

	return responses, total, nil
}

func (s *exampleService) Update(uuid string, req dto.UpdateExampleRequest, updatedByID *uint64) (*dto.ExampleResponse, error) {
	example, err := s.repo.GetByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Example record not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}

	example.Title = req.Title
	example.Description = req.Description
	example.Status = req.Status
	example.UpdatedBy = updatedByID // Rule 65 (Audit)

	if err := s.repo.Update(example); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update example record", err)
	}

	return &dto.ExampleResponse{
		UUID:        example.UUID,
		Title:       example.Title,
		Description: example.Description,
		Status:      example.Status,
		CreatedAt:   example.CreatedAt,
		UpdatedAt:   example.UpdatedAt,
	}, nil
}

func (s *exampleService) Delete(uuid string, deletedByID *uint64) error {
	example, err := s.repo.GetByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NewNotFoundError("Example record not found")
		}
		return apperr.NewDatabaseError("Database failure", err)
	}

	example.DeletedBy = deletedByID // Rule 65 (Audit)
	// Update deleted_by audit field before deleting
	_ = s.repo.Update(example)

	if err := s.repo.Delete(example); err != nil {
		return apperr.NewDatabaseError("Failed to delete example record", err)
	}

	return nil
}
