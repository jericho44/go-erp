package repository

import (
	"fmt"

	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/company/entity"

	"gorm.io/gorm"
)

type CompanyRepository interface {
	// Company
	GetCompany() (*entity.Company, error)
	UpdateCompany(company *entity.Company) error

	// Branch
	CreateBranch(branch *entity.Branch) error
	GetBranchByUUID(uuid string) (*entity.Branch, error)
	ListBranches(params helpers.PaginationParams) ([]entity.Branch, int64, error)
	UpdateBranch(branch *entity.Branch) error
	DeleteBranch(branch *entity.Branch) error

	// Department
	CreateDepartment(dept *entity.Department) error
	GetDepartmentByUUID(uuid string) (*entity.Department, error)
	ListDepartments(params helpers.PaginationParams) ([]entity.Department, int64, error)
	UpdateDepartment(dept *entity.Department) error
	DeleteDepartment(dept *entity.Department) error

	// Position
	CreatePosition(pos *entity.Position) error
	GetPositionByUUID(uuid string) (*entity.Position, error)
	ListPositions(params helpers.PaginationParams) ([]entity.Position, int64, error)
	UpdatePosition(pos *entity.Position) error
	DeletePosition(pos *entity.Position) error
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

// Company Profile is typically singular in ERP setups
func (r *companyRepository) GetCompany() (*entity.Company, error) {
	var comp entity.Company
	err := r.db.Where("deleted_at IS NULL").First(&comp).Error
	if err != nil {
		return nil, err
	}
	return &comp, nil
}

func (r *companyRepository) UpdateCompany(company *entity.Company) error {
	return r.db.Save(company).Error
}

// Branch
func (r *companyRepository) CreateBranch(branch *entity.Branch) error {
	return r.db.Create(branch).Error
}

func (r *companyRepository) GetBranchByUUID(uuid string) (*entity.Branch, error) {
	var branch entity.Branch
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&branch).Error
	if err != nil {
		return nil, err
	}
	return &branch, nil
}

func (r *companyRepository) ListBranches(params helpers.PaginationParams) ([]entity.Branch, int64, error) {
	var branches []entity.Branch
	var total int64
	query := r.db.Model(&entity.Branch{}).Where("deleted_at IS NULL")

	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", searchPattern, searchPattern)
	}

	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortField := "created_at"
	if params.Sort != "" {
		allowedFields := map[string]bool{"name": true, "code": true, "status": true, "created_at": true}
		if allowedFields[params.Sort] {
			sortField = params.Sort
		}
	}
	sortOrder := "desc"
	if params.Order == "asc" || params.Order == "desc" {
		sortOrder = params.Order
	}
	query = query.Order(fmt.Sprintf("%s %s", sortField, sortOrder))

	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&branches).Error
	return branches, total, err
}

func (r *companyRepository) UpdateBranch(branch *entity.Branch) error {
	return r.db.Save(branch).Error
}

func (r *companyRepository) DeleteBranch(branch *entity.Branch) error {
	return r.db.Delete(branch).Error
}

// Department
func (r *companyRepository) CreateDepartment(dept *entity.Department) error {
	return r.db.Create(dept).Error
}

func (r *companyRepository) GetDepartmentByUUID(uuid string) (*entity.Department, error) {
	var dept entity.Department
	err := r.db.Preload("Branch").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&dept).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *companyRepository) ListDepartments(params helpers.PaginationParams) ([]entity.Department, int64, error) {
	var depts []entity.Department
	var total int64
	query := r.db.Model(&entity.Department{}).Preload("Branch").Where("deleted_at IS NULL")

	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", searchPattern, searchPattern)
	}

	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&depts).Error
	return depts, total, err
}

func (r *companyRepository) UpdateDepartment(dept *entity.Department) error {
	return r.db.Save(dept).Error
}

func (r *companyRepository) DeleteDepartment(dept *entity.Department) error {
	return r.db.Delete(dept).Error
}

// Position
func (r *companyRepository) CreatePosition(pos *entity.Position) error {
	return r.db.Create(pos).Error
}

func (r *companyRepository) GetPositionByUUID(uuid string) (*entity.Position, error) {
	var pos entity.Position
	err := r.db.Preload("Department.Branch").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&pos).Error
	if err != nil {
		return nil, err
	}
	return &pos, nil
}

func (r *companyRepository) ListPositions(params helpers.PaginationParams) ([]entity.Position, int64, error) {
	var positions []entity.Position
	var total int64
	query := r.db.Model(&entity.Position{}).Preload("Department.Branch").Where("deleted_at IS NULL")

	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", searchPattern, searchPattern)
	}

	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&positions).Error
	return positions, total, err
}

func (r *companyRepository) UpdatePosition(pos *entity.Position) error {
	return r.db.Save(pos).Error
}

func (r *companyRepository) DeletePosition(pos *entity.Position) error {
	return r.db.Delete(pos).Error
}
