package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/finance/dto"
	"go-boilerplate/internal/modules/finance/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type FinanceController interface {
	// COA
	CreateCOA(c *gin.Context)
	GetCOA(c *gin.Context)
	ListCOA(c *gin.Context)
	DeleteCOA(c *gin.Context)

	// Cash Accounts
	CreateCash(c *gin.Context)
	ListCash(c *gin.Context)

	// Bank Accounts
	CreateBank(c *gin.Context)
	ListBank(c *gin.Context)

	// Journals
	PostJournal(c *gin.Context)
	GetJournal(c *gin.Context)
	ListJournals(c *gin.Context)
}

type financeControllerImpl struct {
	svc service.FinanceService
}

func NewFinanceController(svc service.FinanceService) FinanceController {
	return &financeControllerImpl{svc: svc}
}

func (ctrl *financeControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// COA
func (ctrl *financeControllerImpl) CreateCOA(c *gin.Context) {
	var req dto.CreateCOARequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateCOA(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Chart of account created successfully", res)
}

func (ctrl *financeControllerImpl) GetCOA(c *gin.Context) {
	res, err := ctrl.svc.GetCOAByUUID(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Chart of account retrieved successfully", res)
}

func (ctrl *financeControllerImpl) ListCOA(c *gin.Context) {
	res, err := ctrl.svc.ListCOA()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Chart of accounts retrieved successfully", res)
}

func (ctrl *financeControllerImpl) DeleteCOA(c *gin.Context) {
	_ = ctrl.svc.DeleteCOA(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Chart of account deleted successfully", nil)
}

// Cash
func (ctrl *financeControllerImpl) CreateCash(c *gin.Context) {
	var req dto.CreateCashRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateCash(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Cash account linked successfully", res)
}

func (ctrl *financeControllerImpl) ListCash(c *gin.Context) {
	res, total, _ := ctrl.svc.ListCash(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Cash accounts retrieved successfully", res, 1, 10, total)
}

// Bank
func (ctrl *financeControllerImpl) CreateBank(c *gin.Context) {
	var req dto.CreateBankRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateBank(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Bank account linked successfully", res)
}

func (ctrl *financeControllerImpl) ListBank(c *gin.Context) {
	res, total, _ := ctrl.svc.ListBank(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Bank accounts retrieved successfully", res, 1, 10, total)
}

// Journal
func (ctrl *financeControllerImpl) PostJournal(c *gin.Context) {
	var req dto.CreateJournalRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.PostJournalEntry(nil, req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Journal posted successfully", res)
}

func (ctrl *financeControllerImpl) GetJournal(c *gin.Context) {
	res, err := ctrl.svc.GetJournal(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Journal voucher retrieved successfully", res)
}

func (ctrl *financeControllerImpl) ListJournals(c *gin.Context) {
	res, total, _ := ctrl.svc.ListJournals(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Journals retrieved successfully", res, 1, 10, total)
}
