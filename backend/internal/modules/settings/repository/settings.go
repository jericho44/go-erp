package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"go-boilerplate/internal/modules/settings/entity"

	"gorm.io/gorm"
)

type SettingsRepository interface {
	GetNextSequence(tx *gorm.DB, module string) (string, error)
	ListSequences() ([]entity.NumberingSequence, error)
	UpdateSequence(module string, prefix string, format string) error

	// Company Profile
	GetCompanyProfile() (*entity.CompanyProfile, error)
	UpsertCompanyProfile(profile *entity.CompanyProfile) error

	// System Config
	ListSystemConfigs(group string) ([]entity.SystemConfig, error)
	GetSystemConfig(key string) (*entity.SystemConfig, error)
	UpsertSystemConfig(config *entity.SystemConfig) error
}


type settingsRepository struct {
	db *gorm.DB
}

func NewSettingsRepository(db *gorm.DB) SettingsRepository {
	return &settingsRepository{db: db}
}

func (r *settingsRepository) GetNextSequence(tx *gorm.DB, module string) (string, error) {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}

	var seq entity.NumberingSequence
	// Use row-level locking for concurrency safety
	err := dbInstance.Set("gorm:query_option", "FOR UPDATE").Where("module = ?", module).First(&seq).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Auto create default sequence if not exists
			seq = entity.NumberingSequence{
				Module:       module,
				Prefix:       strings.ToUpper(strings.ReplaceAll(module, "_", "")[:3]),
				Format:       strings.ToUpper(strings.ReplaceAll(module, "_", "")[:3]) + "/{YYYY}/{MM}/{SEQ}",
				NextSequence: 1,
			}
			seq.UUID = fmt.Sprintf("seq-%s", module)
			if createErr := dbInstance.Create(&seq).Error; createErr != nil {
				return "", createErr
			}
		} else {
			return "", err
		}
	}

	now := time.Now()
	yearStr := fmt.Sprintf("%d", now.Year())
	monthStr := fmt.Sprintf("%02d", now.Month())
	seqStr := fmt.Sprintf("%05d", seq.NextSequence)

	// Format sequence string
	formatted := seq.Format
	formatted = strings.ReplaceAll(formatted, "{YYYY}", yearStr)
	formatted = strings.ReplaceAll(formatted, "{MM}", monthStr)
	formatted = strings.ReplaceAll(formatted, "{SEQ}", seqStr)

	// Update next sequence
	seq.NextSequence++
	if err := dbInstance.Save(&seq).Error; err != nil {
		return "", err
	}

	return formatted, nil
}

func (r *settingsRepository) ListSequences() ([]entity.NumberingSequence, error) {
	var seqs []entity.NumberingSequence
	err := r.db.Find(&seqs).Error
	return seqs, err
}

func (r *settingsRepository) UpdateSequence(module string, prefix string, format string) error {
	return r.db.Model(&entity.NumberingSequence{}).
		Where("module = ?", module).
		Updates(map[string]interface{}{"prefix": prefix, "format": format}).Error
}

// Company Profile
func (r *settingsRepository) GetCompanyProfile() (*entity.CompanyProfile, error) {
	var profile entity.CompanyProfile
	err := r.db.Where("deleted_at IS NULL").First(&profile).Error
	return &profile, err
}

func (r *settingsRepository) UpsertCompanyProfile(profile *entity.CompanyProfile) error {
	var existing entity.CompanyProfile
	if r.db.Where("deleted_at IS NULL").First(&existing).Error != nil {
		// Create new
		return r.db.Create(profile).Error
	}
	// Update existing
	existing.Name = profile.Name
	existing.LegalName = profile.LegalName
	existing.TaxNumber = profile.TaxNumber
	existing.Address = profile.Address
	existing.Phone = profile.Phone
	existing.Email = profile.Email
	existing.Website = profile.Website
	existing.FiscalYearStart = profile.FiscalYearStart
	existing.BaseCurrency = profile.BaseCurrency
	if profile.LogoURL != "" {
		existing.LogoURL = profile.LogoURL
	}
	existing.UpdatedBy = profile.UpdatedBy
	return r.db.Save(&existing).Error
}

// System Config
func (r *settingsRepository) ListSystemConfigs(group string) ([]entity.SystemConfig, error) {
	var configs []entity.SystemConfig
	query := r.db.Where("deleted_at IS NULL")
	if group != "" {
		query = query.Where("group = ?", group)
	}
	err := query.Order("group, key").Find(&configs).Error
	return configs, err
}

func (r *settingsRepository) GetSystemConfig(key string) (*entity.SystemConfig, error) {
	var config entity.SystemConfig
	err := r.db.Where("key = ? AND deleted_at IS NULL", key).First(&config).Error
	return &config, err
}

func (r *settingsRepository) UpsertSystemConfig(config *entity.SystemConfig) error {
	var existing entity.SystemConfig
	if r.db.Where("key = ? AND deleted_at IS NULL", config.Key).First(&existing).Error != nil {
		return r.db.Create(config).Error
	}
	existing.Value = config.Value
	existing.UpdatedBy = config.UpdatedBy
	return r.db.Save(&existing).Error
}

