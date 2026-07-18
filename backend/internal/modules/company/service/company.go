package service

import (
	"errors"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/company/dto"
	"go-boilerplate/internal/modules/company/entity"
	"go-boilerplate/internal/modules/company/repository"

	"gorm.io/gorm"
)

type CompanyService interface {
	GetCompany() (*dto.CompanyResponse, error)
	UpdateCompany(req dto.UpdateCompanyRequest, updatedByID *uint64) (*dto.CompanyResponse, error)

	CreateBranch(req dto.CreateBranchRequest, createdByID *uint64) (*dto.BranchResponse, error)
	GetBranchByUUID(uuid string) (*dto.BranchResponse, error)
	ListBranches(params helpers.PaginationParams) ([]dto.BranchResponse, int64, error)
	UpdateBranch(uuid string, req dto.UpdateBranchRequest, updatedByID *uint64) (*dto.BranchResponse, error)
	DeleteBranch(uuid string, deletedByID *uint64) error

	CreateDepartment(req dto.CreateDepartmentRequest, createdByID *uint64) (*dto.DepartmentResponse, error)
	GetDepartmentByUUID(uuid string) (*dto.DepartmentResponse, error)
	ListDepartments(params helpers.PaginationParams) ([]dto.DepartmentResponse, int64, error)
	UpdateDepartment(uuid string, req dto.UpdateDepartmentRequest, updatedByID *uint64) (*dto.DepartmentResponse, error)
	DeleteDepartment(uuid string, deletedByID *uint64) error

	CreatePosition(req dto.CreatePositionRequest, createdByID *uint64) (*dto.PositionResponse, error)
	GetPositionByUUID(uuid string) (*dto.PositionResponse, error)
	ListPositions(params helpers.PaginationParams) ([]dto.PositionResponse, int64, error)
	UpdatePosition(uuid string, req dto.UpdatePositionRequest, updatedByID *uint64) (*dto.PositionResponse, error)
	DeletePosition(uuid string, deletedByID *uint64) error
}

type companyServiceImpl struct {
	repo repository.CompanyRepository
}

func NewCompanyService(repo repository.CompanyRepository) CompanyService {
	return &companyServiceImpl{repo: repo}
}

func (s *companyServiceImpl) GetCompany() (*dto.CompanyResponse, error) {
	c, err := s.repo.GetCompany()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Company profile not found")
		}
		return nil, apperr.NewDatabaseError("Failed to fetch company", err)
	}
	return &dto.CompanyResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		TaxID:     c.TaxID,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		LogoURL:   c.LogoURL,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) UpdateCompany(req dto.UpdateCompanyRequest, updatedByID *uint64) (*dto.CompanyResponse, error) {
	c, err := s.repo.GetCompany()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c = &entity.Company{}
			c.UUID = helpers.GenerateUUID()
		} else {
			return nil, apperr.NewDatabaseError("Failed to fetch company", err)
		}
	}

	c.Name = req.Name
	c.TaxID = req.TaxID
	c.Email = req.Email
	c.Phone = req.Phone
	c.Address = req.Address
	c.LogoURL = req.LogoURL
	c.UpdatedBy = updatedByID

	if err := s.repo.UpdateCompany(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update company", err)
	}

	return &dto.CompanyResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		TaxID:     c.TaxID,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		LogoURL:   c.LogoURL,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

// Branch Service Implementation
func (s *companyServiceImpl) CreateBranch(req dto.CreateBranchRequest, createdByID *uint64) (*dto.BranchResponse, error) {
	status := req.Status
	if status == "" {
		status = "active"
	}
	comp, err := s.repo.GetCompany()
	if err != nil {
		return nil, apperr.NewNotFoundError("Company profile not set up yet. Please update company profile first.")
	}

	b := &entity.Branch{
		CompanyID: comp.ID,
		Name:      req.Name,
		Code:      req.Code,
		Phone:     req.Phone,
		Address:   req.Address,
		Status:    status,
	}
	b.UUID = helpers.GenerateUUID()
	b.CreatedBy = createdByID

	if err := s.repo.CreateBranch(b); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create branch", err)
	}

	return &dto.BranchResponse{
		UUID:      b.UUID,
		Name:      b.Name,
		Code:      b.Code,
		Phone:     b.Phone,
		Address:   b.Address,
		Status:    b.Status,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) GetBranchByUUID(uuid string) (*dto.BranchResponse, error) {
	b, err := s.repo.GetBranchByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Branch not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}
	return &dto.BranchResponse{
		UUID:    b.UUID,
		Name:    b.Name,
		Code:    b.Code,
		Phone:   b.Phone,
		Address: b.Address,
		Status:  b.Status,
	}, nil
}

func (s *companyServiceImpl) ListBranches(params helpers.PaginationParams) ([]dto.BranchResponse, int64, error) {
	records, total, err := s.repo.ListBranches(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}
	res := make([]dto.BranchResponse, len(records))
	for i, r := range records {
		res[i] = dto.BranchResponse{
			UUID:      r.UUID,
			Name:      r.Name,
			Code:      r.Code,
			Phone:     r.Phone,
			Address:   r.Address,
			Status:    r.Status,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *companyServiceImpl) UpdateBranch(uuid string, req dto.UpdateBranchRequest, updatedByID *uint64) (*dto.BranchResponse, error) {
	b, err := s.repo.GetBranchByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Branch not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}

	b.Name = req.Name
	b.Code = req.Code
	b.Phone = req.Phone
	b.Address = req.Address
	b.Status = req.Status
	b.UpdatedBy = updatedByID

	if err := s.repo.UpdateBranch(b); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update branch", err)
	}

	return &dto.BranchResponse{
		UUID:      b.UUID,
		Name:      b.Name,
		Code:      b.Code,
		Phone:     b.Phone,
		Address:   b.Address,
		Status:    b.Status,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) DeleteBranch(uuid string, deletedByID *uint64) error {
	b, err := s.repo.GetBranchByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Branch not found")
	}
	b.DeletedBy = deletedByID
	s.repo.UpdateBranch(b)
	return s.repo.DeleteBranch(b)
}

// Department Service Implementation
func (s *companyServiceImpl) CreateDepartment(req dto.CreateDepartmentRequest, createdByID *uint64) (*dto.DepartmentResponse, error) {
	b, err := s.repo.GetBranchByUUID(req.BranchUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Branch not found")
	}
	status := req.Status
	if status == "" {
		status = "active"
	}
	d := &entity.Department{
		BranchID: b.ID,
		Name:     req.Name,
		Code:     req.Code,
		Status:   status,
	}
	d.UUID = helpers.GenerateUUID()
	d.CreatedBy = createdByID

	if err := s.repo.CreateDepartment(d); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create department", err)
	}

	return &dto.DepartmentResponse{
		UUID: d.UUID,
		Branch: &dto.BranchResponse{
			UUID: b.UUID,
			Name: b.Name,
			Code: b.Code,
		},
		Name:      d.Name,
		Code:      d.Code,
		Status:    d.Status,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) GetDepartmentByUUID(uuid string) (*dto.DepartmentResponse, error) {
	d, err := s.repo.GetDepartmentByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Department not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}
	return &dto.DepartmentResponse{
		UUID: d.UUID,
		Branch: &dto.BranchResponse{
			UUID: d.Branch.UUID,
			Name: d.Branch.Name,
			Code: d.Branch.Code,
		},
		Name:   d.Name,
		Code:   d.Code,
		Status: d.Status,
	}, nil
}

func (s *companyServiceImpl) ListDepartments(params helpers.PaginationParams) ([]dto.DepartmentResponse, int64, error) {
	records, total, err := s.repo.ListDepartments(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}
	res := make([]dto.DepartmentResponse, len(records))
	for i, r := range records {
		var branchRes *dto.BranchResponse
		if r.Branch != nil {
			branchRes = &dto.BranchResponse{
				UUID: r.Branch.UUID,
				Name: r.Branch.Name,
				Code: r.Branch.Code,
			}
		}
		res[i] = dto.DepartmentResponse{
			UUID:      r.UUID,
			Branch:    branchRes,
			Name:      r.Name,
			Code:      r.Code,
			Status:    r.Status,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *companyServiceImpl) UpdateDepartment(uuid string, req dto.UpdateDepartmentRequest, updatedByID *uint64) (*dto.DepartmentResponse, error) {
	d, err := s.repo.GetDepartmentByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Department not found")
	}
	b, err := s.repo.GetBranchByUUID(req.BranchUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Branch not found")
	}

	d.BranchID = b.ID
	d.Name = req.Name
	d.Code = req.Code
	d.Status = req.Status
	d.UpdatedBy = updatedByID

	if err := s.repo.UpdateDepartment(d); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update department", err)
	}

	return &dto.DepartmentResponse{
		UUID: d.UUID,
		Branch: &dto.BranchResponse{
			UUID: b.UUID,
			Name: b.Name,
			Code: b.Code,
		},
		Name:      d.Name,
		Code:      d.Code,
		Status:    d.Status,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) DeleteDepartment(uuid string, deletedByID *uint64) error {
	d, err := s.repo.GetDepartmentByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Department not found")
	}
	d.DeletedBy = deletedByID
	s.repo.UpdateDepartment(d)
	return s.repo.DeleteDepartment(d)
}

// Position Service Implementation
func (s *companyServiceImpl) CreatePosition(req dto.CreatePositionRequest, createdByID *uint64) (*dto.PositionResponse, error) {
	dept, err := s.repo.GetDepartmentByUUID(req.DepartmentUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Department not found")
	}
	status := req.Status
	if status == "" {
		status = "active"
	}
	p := &entity.Position{
		DepartmentID: dept.ID,
		Name:         req.Name,
		Code:         req.Code,
		Grade:        req.Grade,
		Status:       status,
	}
	p.UUID = helpers.GenerateUUID()
	p.CreatedBy = createdByID

	if err := s.repo.CreatePosition(p); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create position", err)
	}

	return &dto.PositionResponse{
		UUID: p.UUID,
		Department: &dto.DepartmentResponse{
			UUID: dept.UUID,
			Name: dept.Name,
			Code: dept.Code,
		},
		Name:      p.Name,
		Code:      p.Code,
		Grade:     p.Grade,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) GetPositionByUUID(uuid string) (*dto.PositionResponse, error) {
	p, err := s.repo.GetPositionByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Position not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}
	return &dto.PositionResponse{
		UUID: p.UUID,
		Department: &dto.DepartmentResponse{
			UUID: p.Department.UUID,
			Name: p.Department.Name,
			Code: p.Department.Code,
		},
		Name:   p.Name,
		Code:   p.Code,
		Grade:  p.Grade,
		Status: p.Status,
	}, nil
}

func (s *companyServiceImpl) ListPositions(params helpers.PaginationParams) ([]dto.PositionResponse, int64, error) {
	records, total, err := s.repo.ListPositions(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}
	res := make([]dto.PositionResponse, len(records))
	for i, r := range records {
		var deptRes *dto.DepartmentResponse
		if r.Department != nil {
			deptRes = &dto.DepartmentResponse{
				UUID: r.Department.UUID,
				Name: r.Department.Name,
				Code: r.Department.Code,
			}
		}
		res[i] = dto.PositionResponse{
			UUID:       r.UUID,
			Department: deptRes,
			Name:       r.Name,
			Code:       r.Code,
			Grade:      r.Grade,
			Status:     r.Status,
			CreatedAt:  r.CreatedAt,
			UpdatedAt:  r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *companyServiceImpl) UpdatePosition(uuid string, req dto.UpdatePositionRequest, updatedByID *uint64) (*dto.PositionResponse, error) {
	p, err := s.repo.GetPositionByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Position not found")
	}
	dept, err := s.repo.GetDepartmentByUUID(req.DepartmentUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Department not found")
	}

	p.DepartmentID = dept.ID
	p.Name = req.Name
	p.Code = req.Code
	p.Grade = req.Grade
	p.Status = req.Status
	p.UpdatedBy = updatedByID

	if err := s.repo.UpdatePosition(p); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update position", err)
	}

	return &dto.PositionResponse{
		UUID: p.UUID,
		Department: &dto.DepartmentResponse{
			UUID: dept.UUID,
			Name: dept.Name,
			Code: dept.Code,
		},
		Name:      p.Name,
		Code:      p.Code,
		Grade:     p.Grade,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}, nil
}

func (s *companyServiceImpl) DeletePosition(uuid string, deletedByID *uint64) error {
	p, err := s.repo.GetPositionByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Position not found")
	}
	p.DeletedBy = deletedByID
	s.repo.UpdatePosition(p)
	return s.repo.DeletePosition(p)
}
