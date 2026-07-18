package service

import (
	"go-boilerplate/internal/modules/settings/dto"
	"go-boilerplate/internal/modules/settings/repository"
)

type SettingsService interface {
	ListSequences() ([]dto.NumberingSequenceResponse, error)
	UpdateSequence(module string, req dto.UpdateSequenceRequest) error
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
