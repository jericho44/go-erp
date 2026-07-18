package service

import (
	"errors"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	authRepository "go-boilerplate/internal/modules/auth/repository"
	companyRepository "go-boilerplate/internal/modules/company/repository"
	"go-boilerplate/internal/modules/employee/dto"
	"go-boilerplate/internal/modules/employee/entity"
	"go-boilerplate/internal/modules/employee/repository"

	companyDto "go-boilerplate/internal/modules/company/dto"

	"gorm.io/gorm"
)

type EmployeeService interface {
	CreateProfile(req dto.CreateEmployeeProfileRequest, createdByID *uint64) (*dto.EmployeeProfileResponse, error)
	GetProfileByUUID(uuid string) (*dto.EmployeeProfileResponse, error)
	ListProfiles(params helpers.PaginationParams) ([]dto.EmployeeProfileResponse, int64, error)
	UpdateProfile(uuid string, req dto.UpdateEmployeeProfileRequest, updatedByID *uint64) (*dto.EmployeeProfileResponse, error)
	DeleteProfile(uuid string, deletedByID *uint64) error

	// Sub-tables
	AddContract(profileUUID string, req dto.CreateContractRequest, createdByID *uint64) (*dto.ContractResponse, error)
	ListContracts(profileUUID string) ([]dto.ContractResponse, error)

	AddEducation(profileUUID string, req dto.CreateEducationRequest, createdByID *uint64) (*dto.EducationResponse, error)
	ListEducations(profileUUID string) ([]dto.EducationResponse, error)

	AddExperience(profileUUID string, req dto.CreateExperienceRequest, createdByID *uint64) (*dto.ExperienceResponse, error)
	ListExperiences(profileUUID string) ([]dto.ExperienceResponse, error)

	AddFamily(profileUUID string, req dto.CreateFamilyRequest, createdByID *uint64) (*dto.FamilyResponse, error)
	ListFamily(profileUUID string) ([]dto.FamilyResponse, error)

	AddDocument(profileUUID string, req dto.CreateDocumentRequest, createdByID *uint64) (*dto.DocumentResponse, error)
	ListDocuments(profileUUID string) ([]dto.DocumentResponse, error)
}

type employeeServiceImpl struct {
	repo       repository.EmployeeRepository
	authRepo   authRepository.AuthRepository
	companyRepo companyRepository.CompanyRepository
}

func NewEmployeeService(repo repository.EmployeeRepository, authRepo authRepository.AuthRepository, companyRepo companyRepository.CompanyRepository) EmployeeService {
	return &employeeServiceImpl{
		repo:        repo,
		authRepo:    authRepo,
		companyRepo: companyRepo,
	}
}

func (s *employeeServiceImpl) CreateProfile(req dto.CreateEmployeeProfileRequest, createdByID *uint64) (*dto.EmployeeProfileResponse, error) {
	pos, err := s.companyRepo.GetPositionByUUID(req.PositionUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Position not found")
	}

	var userID *uint64
	if req.UserUUID != "" {
		u, err := s.authRepo.GetUserByUUID(req.UserUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("User login account not found")
		}
		userID = &u.ID
	}

	status := req.Status
	if status == "" {
		status = "active"
	}

	p := &entity.EmployeeProfile{
		UserID:         userID,
		PositionID:     pos.ID,
		EmployeeNumber: req.EmployeeNumber,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Gender:         req.Gender,
		BirthDate:      req.BirthDate,
		JoinDate:       req.JoinDate,
		Status:         status,
	}
	p.UUID = helpers.GenerateUUID()
	p.CreatedBy = createdByID

	if err := s.repo.CreateProfile(p); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create employee profile", err)
	}

	return &dto.EmployeeProfileResponse{
		UUID:           p.UUID,
		EmployeeNumber: p.EmployeeNumber,
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		Gender:         p.Gender,
		BirthDate:      p.BirthDate,
		JoinDate:       p.JoinDate,
		Status:         p.Status,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (s *employeeServiceImpl) GetProfileByUUID(uuid string) (*dto.EmployeeProfileResponse, error) {
	p, err := s.repo.GetProfileByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Employee profile not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}

	var posRes *companyDto.PositionResponse
	if p.Position != nil {
		posRes = &companyDto.PositionResponse{
			UUID:  p.Position.UUID,
			Name:  p.Position.Name,
			Code:  p.Position.Code,
			Grade: p.Position.Grade,
		}
		if p.Position.Department != nil {
			posRes.Department = &companyDto.DepartmentResponse{
				UUID: p.Position.Department.UUID,
				Name: p.Position.Department.Name,
				Code: p.Position.Department.Code,
			}
			if p.Position.Department.Branch != nil {
				posRes.Department.Branch = &companyDto.BranchResponse{
					UUID: p.Position.Department.Branch.UUID,
					Name: p.Position.Department.Branch.Name,
					Code: p.Position.Department.Branch.Code,
				}
			}
		}
	}

	return &dto.EmployeeProfileResponse{
		UUID:           p.UUID,
		EmployeeNumber: p.EmployeeNumber,
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		Gender:         p.Gender,
		BirthDate:      p.BirthDate,
		JoinDate:       p.JoinDate,
		Status:         p.Status,
		Position:       posRes,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (s *employeeServiceImpl) ListProfiles(params helpers.PaginationParams) ([]dto.EmployeeProfileResponse, int64, error) {
	records, total, err := s.repo.ListProfiles(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}

	res := make([]dto.EmployeeProfileResponse, len(records))
	for i, r := range records {
		var posRes *companyDto.PositionResponse
		if r.Position != nil {
			posRes = &companyDto.PositionResponse{
				UUID:  r.Position.UUID,
				Name:  r.Position.Name,
				Code:  r.Position.Code,
				Grade: r.Position.Grade,
			}
			if r.Position.Department != nil {
				posRes.Department = &companyDto.DepartmentResponse{
					UUID: r.Position.Department.UUID,
					Name: r.Position.Department.Name,
					Code: r.Position.Department.Code,
				}
			}
		}

		res[i] = dto.EmployeeProfileResponse{
			UUID:           r.UUID,
			EmployeeNumber: r.EmployeeNumber,
			FirstName:      r.FirstName,
			LastName:       r.LastName,
			Gender:         r.Gender,
			BirthDate:      r.BirthDate,
			JoinDate:       r.JoinDate,
			Status:         r.Status,
			Position:       posRes,
			CreatedAt:      r.CreatedAt,
			UpdatedAt:      r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *employeeServiceImpl) UpdateProfile(uuid string, req dto.UpdateEmployeeProfileRequest, updatedByID *uint64) (*dto.EmployeeProfileResponse, error) {
	p, err := s.repo.GetProfileByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}

	pos, err := s.companyRepo.GetPositionByUUID(req.PositionUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Position not found")
	}

	p.PositionID = pos.ID
	p.EmployeeNumber = req.EmployeeNumber
	p.FirstName = req.FirstName
	p.LastName = req.LastName
	p.Gender = req.Gender
	p.BirthDate = req.BirthDate
	p.JoinDate = req.JoinDate
	p.Status = req.Status
	p.UpdatedBy = updatedByID

	if err := s.repo.UpdateProfile(p); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update profile", err)
	}

	return &dto.EmployeeProfileResponse{
		UUID:           p.UUID,
		EmployeeNumber: p.EmployeeNumber,
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		Gender:         p.Gender,
		BirthDate:      p.BirthDate,
		JoinDate:       p.JoinDate,
		Status:         p.Status,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (s *employeeServiceImpl) DeleteProfile(uuid string, deletedByID *uint64) error {
	p, err := s.repo.GetProfileByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Employee profile not found")
	}
	p.DeletedBy = deletedByID
	s.repo.UpdateProfile(p)
	return s.repo.DeleteProfile(p)
}

// Sub-tables: Contract
func (s *employeeServiceImpl) AddContract(profileUUID string, req dto.CreateContractRequest, createdByID *uint64) (*dto.ContractResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	c := &entity.EmployeeContract{
		EmployeeProfileID: p.ID,
		ContractNumber:    req.ContractNumber,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		Type:              req.Type,
		Status:            "active",
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID

	if err := s.repo.CreateContract(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to add contract", err)
	}
	return &dto.ContractResponse{
		UUID:           c.UUID,
		ContractNumber: c.ContractNumber,
		StartDate:      c.StartDate,
		EndDate:        c.EndDate,
		Type:           c.Type,
		Status:         c.Status,
	}, nil
}

func (s *employeeServiceImpl) ListContracts(profileUUID string) ([]dto.ContractResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	records, err := s.repo.ListContracts(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.ContractResponse, len(records))
	for i, r := range records {
		res[i] = dto.ContractResponse{
			UUID:           r.UUID,
			ContractNumber: r.ContractNumber,
			StartDate:      r.StartDate,
			EndDate:        r.EndDate,
			Type:           r.Type,
			Status:         r.Status,
		}
	}
	return res, nil
}

// Education
func (s *employeeServiceImpl) AddEducation(profileUUID string, req dto.CreateEducationRequest, createdByID *uint64) (*dto.EducationResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	e := &entity.EmployeeEducation{
		EmployeeProfileID: p.ID,
		Institution:       req.Institution,
		Degree:            req.Degree,
		Major:             req.Major,
		StartYear:         req.StartYear,
		EndYear:           req.EndYear,
	}
	e.UUID = helpers.GenerateUUID()
	e.CreatedBy = createdByID

	if err := s.repo.CreateEducation(e); err != nil {
		return nil, apperr.NewDatabaseError("Failed to add education", err)
	}
	return &dto.EducationResponse{
		UUID:        e.UUID,
		Institution: e.Institution,
		Degree:      e.Degree,
		Major:       e.Major,
		StartYear:   e.StartYear,
		EndYear:     e.EndYear,
	}, nil
}

func (s *employeeServiceImpl) ListEducations(profileUUID string) ([]dto.EducationResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	records, err := s.repo.ListEducations(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.EducationResponse, len(records))
	for i, r := range records {
		res[i] = dto.EducationResponse{
			UUID:        r.UUID,
			Institution: r.Institution,
			Degree:      r.Degree,
			Major:       r.Major,
			StartYear:   r.StartYear,
			EndYear:     r.EndYear,
		}
	}
	return res, nil
}

// Experience
func (s *employeeServiceImpl) AddExperience(profileUUID string, req dto.CreateExperienceRequest, createdByID *uint64) (*dto.ExperienceResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	ex := &entity.EmployeeExperience{
		EmployeeProfileID: p.ID,
		CompanyName:       req.CompanyName,
		Position:          req.Position,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		Description:       req.Description,
	}
	ex.UUID = helpers.GenerateUUID()
	ex.CreatedBy = createdByID

	if err := s.repo.CreateExperience(ex); err != nil {
		return nil, apperr.NewDatabaseError("Failed to add experience", err)
	}
	return &dto.ExperienceResponse{
		UUID:        ex.UUID,
		CompanyName: ex.CompanyName,
		Position:    ex.Position,
		StartDate:   ex.StartDate,
		EndDate:     ex.EndDate,
		Description: ex.Description,
	}, nil
}

func (s *employeeServiceImpl) ListExperiences(profileUUID string) ([]dto.ExperienceResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	records, err := s.repo.ListExperiences(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.ExperienceResponse, len(records))
	for i, r := range records {
		res[i] = dto.ExperienceResponse{
			UUID:        r.UUID,
			CompanyName: r.CompanyName,
			Position:    r.Position,
			StartDate:   r.StartDate,
			EndDate:     r.EndDate,
			Description: r.Description,
		}
	}
	return res, nil
}

// Family
func (s *employeeServiceImpl) AddFamily(profileUUID string, req dto.CreateFamilyRequest, createdByID *uint64) (*dto.FamilyResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	f := &entity.EmployeeFamily{
		EmployeeProfileID: p.ID,
		Name:              req.Name,
		Relationship:      req.Relationship,
		Gender:            req.Gender,
		BirthDate:         req.BirthDate,
	}
	f.UUID = helpers.GenerateUUID()
	f.CreatedBy = createdByID

	if err := s.repo.CreateFamily(f); err != nil {
		return nil, apperr.NewDatabaseError("Failed to add family member", err)
	}
	return &dto.FamilyResponse{
		UUID:         f.UUID,
		Name:         f.Name,
		Relationship: f.Relationship,
		Gender:       f.Gender,
		BirthDate:    f.BirthDate,
	}, nil
}

func (s *employeeServiceImpl) ListFamily(profileUUID string) ([]dto.FamilyResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	records, err := s.repo.ListFamily(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.FamilyResponse, len(records))
	for i, r := range records {
		res[i] = dto.FamilyResponse{
			UUID:         r.UUID,
			Name:         r.Name,
			Relationship: r.Relationship,
			Gender:       r.Gender,
			BirthDate:    r.BirthDate,
		}
	}
	return res, nil
}

// Document
func (s *employeeServiceImpl) AddDocument(profileUUID string, req dto.CreateDocumentRequest, createdByID *uint64) (*dto.DocumentResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	d := &entity.EmployeeDocument{
		EmployeeProfileID: p.ID,
		DocumentType:      req.DocumentType,
		DocumentName:      req.DocumentName,
		FileURL:           req.FileURL,
	}
	d.UUID = helpers.GenerateUUID()
	d.CreatedBy = createdByID

	if err := s.repo.CreateDocument(d); err != nil {
		return nil, apperr.NewDatabaseError("Failed to add document", err)
	}
	return &dto.DocumentResponse{
		UUID:         d.UUID,
		DocumentType: d.DocumentType,
		DocumentName: d.DocumentName,
		FileURL:      d.FileURL,
	}, nil
}

func (s *employeeServiceImpl) ListDocuments(profileUUID string) ([]dto.DocumentResponse, error) {
	p, err := s.repo.GetProfileByUUID(profileUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Employee profile not found")
	}
	records, err := s.repo.ListDocuments(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.DocumentResponse, len(records))
	for i, r := range records {
		res[i] = dto.DocumentResponse{
			UUID:         r.UUID,
			DocumentType: r.DocumentType,
			DocumentName: r.DocumentName,
			FileURL:      r.FileURL,
		}
	}
	return res, nil
}
