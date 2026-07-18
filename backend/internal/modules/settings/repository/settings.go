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
