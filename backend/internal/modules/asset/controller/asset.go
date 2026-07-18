package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/asset/dto"
	"go-boilerplate/internal/modules/asset/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type AssetController interface {
	// Category
	CreateCategory(c *gin.Context)
	ListCategories(c *gin.Context)

	// Asset
	CreateAsset(c *gin.Context)
	GetAsset(c *gin.Context)
	ListAssets(c *gin.Context)

	// Depreciation calculations
	CalculateDepreciation(c *gin.Context)
	ListDepreciations(c *gin.Context)
}

type assetControllerImpl struct {
	svc service.AssetService
}

func NewAssetController(svc service.AssetService) AssetController {
	return &assetControllerImpl{svc: svc}
}

func (ctrl *assetControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// Category
func (ctrl *assetControllerImpl) CreateCategory(c *gin.Context) {
	var req dto.CreateAssetCategoryRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateCategory(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Asset category created successfully", res)
}

func (ctrl *assetControllerImpl) ListCategories(c *gin.Context) {
	res, err := ctrl.svc.ListCategories()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Asset categories retrieved successfully", res)
}

// Asset
func (ctrl *assetControllerImpl) CreateAsset(c *gin.Context) {
	var req dto.CreateAssetRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateAsset(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Asset registered and posted successfully", res)
}

func (ctrl *assetControllerImpl) GetAsset(c *gin.Context) {
	res, err := ctrl.svc.GetAsset(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Asset retrieved successfully", res)
}

func (ctrl *assetControllerImpl) ListAssets(c *gin.Context) {
	res, total, _ := ctrl.svc.ListAssets(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Assets retrieved successfully", res, 1, 10, total)
}

// Depreciation
func (ctrl *assetControllerImpl) CalculateDepreciation(c *gin.Context) {
	res, err := ctrl.svc.CalculateDepreciation(c.Param("uuid"), ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Asset depreciated and posted successfully", res)
}

func (ctrl *assetControllerImpl) ListDepreciations(c *gin.Context) {
	res, err := ctrl.svc.ListDepreciations(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Asset depreciation history retrieved successfully", res)
}
