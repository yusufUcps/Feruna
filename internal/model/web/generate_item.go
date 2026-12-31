package web

import "github.com/yusufUcps/Feruna/internal/model/domain"

type GenerateItemRequest struct {
	Description string `json:"description" validate:"required,min=10"`
	EffectCount int    `json:"effect_count,omitempty" validate:"omitempty,gte=1,lte=6"`
	SkillCount  int    `json:"skill_count,omitempty" validate:"omitempty,gte=1,lte=6"`
	Language    string `json:"language,omitempty"`
}

type GeneratedItemEffect struct {
	Stat      string `json:"stat,omitempty"`
	Bonus     int    `json:"bonus,omitempty"`
	SkillName string `json:"skill_name,omitempty"`
	SkillProb int    `json:"skill_prob,omitempty"`
}

type GeneratedItemDex struct {
	ID          uint                  `json:"id"`
	Image       string                `json:"image"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Type        string                `json:"type"`
	Rarity      string                `json:"rarity"`
	Attributes  []domain.Attribute    `json:"attributes"`
	Effects     []GeneratedItemEffect `json:"effects"`
}

type GenerateItemResponse struct {
	Description string            `json:"description"`
	Prompt      string            `json:"prompt"`
	ItemDex     GeneratedItemDex  `json:"item_dex"`
	SkillDexes  []domain.SkillDex `json:"skill_dexes"`
}
