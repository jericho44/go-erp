package dto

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
