package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/employee/entity"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	// Employee Profile
	CreateProfile(profile *entity.EmployeeProfile) error
	GetProfileByUUID(uuid string) (*entity.EmployeeProfile, error)
	ListProfiles(params helpers.PaginationParams) ([]entity.EmployeeProfile, int64, error)
	UpdateProfile(profile *entity.EmployeeProfile) error
	DeleteProfile(profile *entity.EmployeeProfile) error

	// Sub-tables standard CRUD
	CreateContract(c *entity.EmployeeContract) error
	ListContracts(profileID uint64) ([]entity.EmployeeContract, error)
	DeleteContract(c *entity.EmployeeContract) error

	CreateEducation(e *entity.EmployeeEducation) error
	ListEducations(profileID uint64) ([]entity.EmployeeEducation, error)
	DeleteEducation(e *entity.EmployeeEducation) error

	CreateExperience(ex *entity.EmployeeExperience) error
	ListExperiences(profileID uint64) ([]entity.EmployeeExperience, error)
	DeleteExperience(ex *entity.EmployeeExperience) error

	CreateFamily(f *entity.EmployeeFamily) error
	ListFamily(profileID uint64) ([]entity.EmployeeFamily, error)
	DeleteFamily(f *entity.EmployeeFamily) error

	CreateDocument(d *entity.EmployeeDocument) error
	ListDocuments(profileID uint64) ([]entity.EmployeeDocument, error)
	DeleteDocument(d *entity.EmployeeDocument) error
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

// Profile
func (r *employeeRepository) CreateProfile(profile *entity.EmployeeProfile) error {
	return r.db.Create(profile).Error
}

func (r *employeeRepository) GetProfileByUUID(uuid string) (*entity.EmployeeProfile, error) {
	var profile entity.EmployeeProfile
	err := r.db.Preload("User").Preload("Position.Department.Branch").
		Where("uuid = ? AND deleted_at IS NULL", uuid).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *employeeRepository) ListProfiles(params helpers.PaginationParams) ([]entity.EmployeeProfile, int64, error) {
	var profiles []entity.EmployeeProfile
	var total int64
	query := r.db.Model(&entity.EmployeeProfile{}).Preload("Position.Department.Branch").Where("deleted_at IS NULL")

	if params.Search != "" {
		searchPattern := "%" + params.Search + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR employee_number LIKE ?", searchPattern, searchPattern, searchPattern)
	}

	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&profiles).Error
	return profiles, total, err
}

func (r *employeeRepository) UpdateProfile(profile *entity.EmployeeProfile) error {
	return r.db.Save(profile).Error
}

func (r *employeeRepository) DeleteProfile(profile *entity.EmployeeProfile) error {
	return r.db.Delete(profile).Error
}

// Contract
func (r *employeeRepository) CreateContract(c *entity.EmployeeContract) error {
	return r.db.Create(c).Error
}
func (r *employeeRepository) ListContracts(profileID uint64) ([]entity.EmployeeContract, error) {
	var res []entity.EmployeeContract
	err := r.db.Where("employee_profile_id = ? AND deleted_at IS NULL", profileID).Find(&res).Error
	return res, err
}
func (r *employeeRepository) DeleteContract(c *entity.EmployeeContract) error {
	return r.db.Delete(c).Error
}

// Education
func (r *employeeRepository) CreateEducation(e *entity.EmployeeEducation) error {
	return r.db.Create(e).Error
}
func (r *employeeRepository) ListEducations(profileID uint64) ([]entity.EmployeeEducation, error) {
	var res []entity.EmployeeEducation
	err := r.db.Where("employee_profile_id = ? AND deleted_at IS NULL", profileID).Find(&res).Error
	return res, err
}
func (r *employeeRepository) DeleteEducation(e *entity.EmployeeEducation) error {
	return r.db.Delete(e).Error
}

// Experience
func (r *employeeRepository) CreateExperience(ex *entity.EmployeeExperience) error {
	return r.db.Create(ex).Error
}
func (r *employeeRepository) ListExperiences(profileID uint64) ([]entity.EmployeeExperience, error) {
	var res []entity.EmployeeExperience
	err := r.db.Where("employee_profile_id = ? AND deleted_at IS NULL", profileID).Find(&res).Error
	return res, err
}
func (r *employeeRepository) DeleteExperience(ex *entity.EmployeeExperience) error {
	return r.db.Delete(ex).Error
}

// Family
func (r *employeeRepository) CreateFamily(f *entity.EmployeeFamily) error {
	return r.db.Create(f).Error
}
func (r *employeeRepository) ListFamily(profileID uint64) ([]entity.EmployeeFamily, error) {
	var res []entity.EmployeeFamily
	err := r.db.Where("employee_profile_id = ? AND deleted_at IS NULL", profileID).Find(&res).Error
	return res, err
}
func (r *employeeRepository) DeleteFamily(f *entity.EmployeeFamily) error {
	return r.db.Delete(f).Error
}

// Document
func (r *employeeRepository) CreateDocument(d *entity.EmployeeDocument) error {
	return r.db.Create(d).Error
}
func (r *employeeRepository) ListDocuments(profileID uint64) ([]entity.EmployeeDocument, error) {
	var res []entity.EmployeeDocument
	err := r.db.Where("employee_profile_id = ? AND deleted_at IS NULL", profileID).Find(&res).Error
	return res, err
}
func (r *employeeRepository) DeleteDocument(d *entity.EmployeeDocument) error {
	return r.db.Delete(d).Error
}
