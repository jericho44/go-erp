package service

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/settings/dto"
	"go-boilerplate/internal/modules/settings/entity"
	"go-boilerplate/internal/modules/settings/repository"
)

type SettingsService interface {
	ListSequences() ([]dto.NumberingSequenceResponse, error)
	UpdateSequence(module string, req dto.UpdateSequenceRequest) error

	// Company Profile
	GetCompanyProfile() (*dto.CompanyProfileResponse, error)
	UpdateCompanyProfile(req dto.UpdateCompanyProfileRequest, updatedByID *uint64) (*dto.CompanyProfileResponse, error)

	// System Config
	ListSystemConfigs(group string) ([]dto.SystemConfigResponse, error)
	UpsertSystemConfig(req dto.CreateSystemConfigRequest, updatedByID *uint64) (*dto.SystemConfigResponse, error)
	UpdateSystemConfigValue(key, value string, updatedByID *uint64) (*dto.SystemConfigResponse, error)
}

type settingsServiceImpl struct {
	repo repository.SettingsRepository
}

func NewSettingsService(repo repository.SettingsRepository) SettingsService {
	return &settingsServiceImpl{repo: repo}
}

func (s *settingsServiceImpl) ListSequences() ([]dto.NumberingSequenceResponse, error) {
	records, err := s.repo.ListSequences()
	if err != nil {
		return nil, err
	}
	res := make([]dto.NumberingSequenceResponse, len(records))
	for i, r := range records {
		res[i] = dto.NumberingSequenceResponse{
			UUID:         r.UUID,
			Module:       r.Module,
			Prefix:       r.Prefix,
			Format:       r.Format,
			NextSequence: r.NextSequence,
		}
	}
	return res, nil
}

func (s *settingsServiceImpl) UpdateSequence(module string, req dto.UpdateSequenceRequest) error {
	return s.repo.UpdateSequence(module, req.Prefix, req.Format)
}

// Company Profile
func (s *settingsServiceImpl) GetCompanyProfile() (*dto.CompanyProfileResponse, error) {
	profile, err := s.repo.GetCompanyProfile()
	if err != nil {
		// Return empty profile if not set
		return &dto.CompanyProfileResponse{
			Name:            "My Company",
			FiscalYearStart: 1,
			BaseCurrency:    "IDR",
		}, nil
	}
	return &dto.CompanyProfileResponse{
		UUID:            profile.UUID,
		Name:            profile.Name,
		LegalName:       profile.LegalName,
		TaxNumber:       profile.TaxNumber,
		Address:         profile.Address,
		Phone:           profile.Phone,
		Email:           profile.Email,
		Website:         profile.Website,
		FiscalYearStart: profile.FiscalYearStart,
		BaseCurrency:    profile.BaseCurrency,
		LogoURL:         profile.LogoURL,
	}, nil
}

func (s *settingsServiceImpl) UpdateCompanyProfile(req dto.UpdateCompanyProfileRequest, updatedByID *uint64) (*dto.CompanyProfileResponse, error) {
	profile := &entity.CompanyProfile{
		Name:            req.Name,
		LegalName:       req.LegalName,
		TaxNumber:       req.TaxNumber,
		Address:         req.Address,
		Phone:           req.Phone,
		Email:           req.Email,
		Website:         req.Website,
		FiscalYearStart: req.FiscalYearStart,
		BaseCurrency:    req.BaseCurrency,
		LogoURL:         req.LogoURL,
	}
	if profile.FiscalYearStart == 0 {
		profile.FiscalYearStart = 1
	}
	profile.UUID = helpers.GenerateUUID()
	profile.UpdatedBy = updatedByID

	if err := s.repo.UpsertCompanyProfile(profile); err != nil {
		return nil, err
	}
	return s.GetCompanyProfile()
}

// System Config
func (s *settingsServiceImpl) ListSystemConfigs(group string) ([]dto.SystemConfigResponse, error) {
	configs, err := s.repo.ListSystemConfigs(group)
	if err != nil {
		return nil, err
	}
	res := make([]dto.SystemConfigResponse, len(configs))
	for i, c := range configs {
		res[i] = dto.SystemConfigResponse{
			UUID:  c.UUID,
			Key:   c.Key,
			Value: c.Value,
			Group: c.Group,
			Label: c.Label,
		}
	}
	return res, nil
}

func (s *settingsServiceImpl) UpsertSystemConfig(req dto.CreateSystemConfigRequest, updatedByID *uint64) (*dto.SystemConfigResponse, error) {
	config := &entity.SystemConfig{
		Key:   req.Key,
		Value: req.Value,
		Group: req.Group,
		Label: req.Label,
	}
	config.UUID = helpers.GenerateUUID()
	config.UpdatedBy = updatedByID

	if err := s.repo.UpsertSystemConfig(config); err != nil {
		return nil, err
	}

	saved, _ := s.repo.GetSystemConfig(req.Key)
	return &dto.SystemConfigResponse{
		UUID:  saved.UUID,
		Key:   saved.Key,
		Value: saved.Value,
		Group: saved.Group,
		Label: saved.Label,
	}, nil
}

func (s *settingsServiceImpl) UpdateSystemConfigValue(key, value string, updatedByID *uint64) (*dto.SystemConfigResponse, error) {
	config := &entity.SystemConfig{
		Key:   key,
		Value: value,
	}
	config.UUID = helpers.GenerateUUID()
	config.UpdatedBy = updatedByID

	if err := s.repo.UpsertSystemConfig(config); err != nil {
		return nil, err
	}
	saved, _ := s.repo.GetSystemConfig(key)
	return &dto.SystemConfigResponse{
		UUID:  saved.UUID,
		Key:   saved.Key,
		Value: saved.Value,
		Group: saved.Group,
		Label: saved.Label,
	}, nil
}

