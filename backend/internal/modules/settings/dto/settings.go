package dto

// --- Numbering Sequence ---
type NumberingSequenceResponse struct {
	UUID         string `json:"uuid"`
	Module       string `json:"module"`
	Prefix       string `json:"prefix"`
	Format       string `json:"format"`
	NextSequence int    `json:"next_sequence"`
}

type UpdateSequenceRequest struct {
	Prefix string `json:"prefix" binding:"required"`
	Format string `json:"format" binding:"required"`
}

// --- Company Profile ---
type CompanyProfileResponse struct {
	UUID            string `json:"uuid"`
	Name            string `json:"name"`
	LegalName       string `json:"legal_name"`
	TaxNumber       string `json:"tax_number"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	Email           string `json:"email"`
	Website         string `json:"website"`
	FiscalYearStart int    `json:"fiscal_year_start"`
	BaseCurrency    string `json:"base_currency"`
	LogoURL         string `json:"logo_url"`
}

type UpdateCompanyProfileRequest struct {
	Name            string `json:"name" binding:"required,min=2,max=255"`
	LegalName       string `json:"legal_name"`
	TaxNumber       string `json:"tax_number"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	Email           string `json:"email"`
	Website         string `json:"website"`
	FiscalYearStart int    `json:"fiscal_year_start" binding:"min=1,max=12"`
	BaseCurrency    string `json:"base_currency"`
	LogoURL         string `json:"logo_url"`
}

// --- System Config ---
type SystemConfigResponse struct {
	UUID  string `json:"uuid"`
	Key   string `json:"key"`
	Value string `json:"value"`
	Group string `json:"group"`
	Label string `json:"label"`
}

type UpdateSystemConfigRequest struct {
	Value string `json:"value" binding:"required"`
}

type CreateSystemConfigRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
	Group string `json:"group" binding:"required"`
	Label string `json:"label"`
}

