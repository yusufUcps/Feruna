package web

import "github.com/yusufUcps/Feruna/internal/model/domain"

type GenerateTechniqueRequest struct {
	Description string `json:"description" validate:"required,min=10"`
	Language    string `json:"language,omitempty"`
}

type GenerateTechniqueResponse struct {
	Description  string              `json:"description"`
	Prompt       string              `json:"prompt"`
	TechniqueDex domain.TechniqueDex `json:"technique_dex"`
}
