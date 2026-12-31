package web

import "github.com/yusufUcps/Feruna/internal/model/domain"

type GenerateBeastRequest struct {
	Description string `json:"description" validate:"required,min=10"`
	SkillCount  int    `json:"skill_count,omitempty"`
	Language    string `json:"language,omitempty"`
}

type GenerateBeastResponse struct {
	Description string          `json:"description"`
	Prompt      string          `json:"prompt"`
	BeastDex    domain.BeastDex `json:"beast_dex"`
}
