package web

import "github.com/yusufUcps/Feruna/internal/model/domain"

type GenerateEvolveRecipeItemRequest struct {
	ItemDexID uint `json:"item_dex_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required,gte=1"`
}

type GenerateEvolveRecipeRequest struct {
	BeastID  uint                              `json:"beast_id" validate:"required"`
	Items    []GenerateEvolveRecipeItemRequest `json:"items" validate:"required,min=1,dive"`
	Language string                            `json:"language,omitempty"`
}

type GenerateEvolveRecipeResponse struct {
	Recipe domain.EvolveRecipe `json:"recipe"`
}

type GenerateEvolveRecipeOpenAIItem struct {
	ItemDexID   uint                `json:"item_dex_id"`
	Quantity    int                 `json:"quantity"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Type        string              `json:"type"`
	Rarity      string              `json:"rarity"`
	Attributes  []domain.Attribute  `json:"attributes"`
	Effects     []domain.ItemEffect `json:"effects"`
}

type GenerateEvolveRecipeOpenAIRequest struct {
	Beast            *domain.Beast                    `json:"beast"`
	Items            []GenerateEvolveRecipeOpenAIItem `json:"items"`
	TargetQuality    string                           `json:"target_quality,omitempty"`
	InfluenceSummary string                           `json:"influence_summary,omitempty"`
	Language         string                           `json:"language,omitempty"`
}
