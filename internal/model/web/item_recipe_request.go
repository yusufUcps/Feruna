package web

import "github.com/yusufUcps/Feruna/internal/model/domain"

type GenerateItemRecipeIngredientRequest struct {
	ItemDexID uint `json:"item_dex_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required,gte=1"`
}

type GenerateItemRecipeRequest struct {
	TechniqueID uint                                  `json:"technique_id" validate:"required"`
	Ingredients []GenerateItemRecipeIngredientRequest `json:"ingredients" validate:"required,min=1,dive"`
	Language    string                                `json:"language,omitempty"`
}

type GenerateItemRecipeResponse struct {
	Recipe domain.ItemRecipe `json:"recipe"`
}

type GenerateItemRecipeOpenAIIngredient struct {
	ItemDexID   uint                `json:"item_dex_id"`
	Quantity    int                 `json:"quantity"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Type        string              `json:"type"`
	Rarity      string              `json:"rarity"`
	Attributes  []domain.Attribute  `json:"attributes"`
	Effects     []domain.ItemEffect `json:"effects"`
}

type GenerateItemRecipeOpenAIRequest struct {
	Technique   *domain.Technique                    `json:"technique"`
	Ingredients []GenerateItemRecipeOpenAIIngredient `json:"ingredients"`
	Language    string                               `json:"language,omitempty"`
}
