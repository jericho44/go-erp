package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/asset/entity"

	"gorm.io/gorm"
)

type AssetRepository interface {
	// Category
	CreateCategory(cat *entity.AssetCategory) error
	GetCategoryByUUID(uuid string) (*entity.AssetCategory, error)
	ListCategories() ([]entity.AssetCategory, error)

	// Asset
	CreateAsset(asset *entity.Asset) error
	GetAssetByUUID(uuid string) (*entity.Asset, error)
	ListAssets(params helpers.PaginationParams) ([]entity.Asset, int64, error)
	UpdateAsset(tx *gorm.DB, asset *entity.Asset) error

	// Depreciation
	CreateDepreciation(tx *gorm.DB, dep *entity.AssetDepreciation) error
	ListDepreciations(assetID uint64) ([]entity.AssetDepreciation, error)

	Transaction(fn func(tx *gorm.DB) error) error
}

type assetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// Category
func (r *assetRepository) CreateCategory(cat *entity.AssetCategory) error {
	return r.db.Create(cat).Error
}
func (r *assetRepository) GetCategoryByUUID(uuid string) (*entity.AssetCategory, error) {
	var cat entity.AssetCategory
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&cat).Error
	return &cat, err
}
func (r *assetRepository) ListCategories() ([]entity.AssetCategory, error) {
	var cats []entity.AssetCategory
	err := r.db.Where("deleted_at IS NULL").Find(&cats).Error
	return cats, err
}

// Asset
func (r *assetRepository) CreateAsset(asset *entity.Asset) error {
	return r.db.Create(asset).Error
}
func (r *assetRepository) GetAssetByUUID(uuid string) (*entity.Asset, error) {
	var asset entity.Asset
	err := r.db.Preload("AssetCategory").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&asset).Error
	return &asset, err
}
func (r *assetRepository) ListAssets(params helpers.PaginationParams) ([]entity.Asset, int64, error) {
	var records []entity.Asset
	var total int64
	query := r.db.Model(&entity.Asset{}).Preload("AssetCategory").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *assetRepository) UpdateAsset(tx *gorm.DB, asset *entity.Asset) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(asset).Error
}

// Depreciation
func (r *assetRepository) CreateDepreciation(tx *gorm.DB, dep *entity.AssetDepreciation) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(dep).Error
}
func (r *assetRepository) ListDepreciations(assetID uint64) ([]entity.AssetDepreciation, error) {
	var deps []entity.AssetDepreciation
	err := r.db.Where("asset_id = ? AND deleted_at IS NULL", assetID).Order("depreciation_date desc").Find(&deps).Error
	return deps, err
}
