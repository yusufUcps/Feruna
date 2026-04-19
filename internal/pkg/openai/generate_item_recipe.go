package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (o *OpenAiImpl) GenerateItemRecipe(ctx context.Context, request web.GenerateItemRecipeOpenAIRequest) (*web.GenerateItemResponse, error) {
	if request.Technique == nil {
		return nil, fmt.Errorf("technique is required")
	}

	if len(request.Ingredients) == 0 {
		return nil, fmt.Errorf("ingredient list is required")
	}

	if strings.TrimSpace(request.Language) == "" {
		request.Language = "id"
	}

	contextPayload := struct {
		Technique   interface{}                              `json:"technique"`
		Ingredients []web.GenerateItemRecipeOpenAIIngredient `json:"ingredients"`
	}{
		Technique:   request.Technique,
		Ingredients: request.Ingredients,
	}

	rawContext, err := json.Marshal(contextPayload)
	if err != nil {
		return nil, err
	}

	return o.GenerateItem(ctx, web.GenerateItemRequest{
		Description: fmt.Sprintf(
			"Craft exactly one brand-new item dex from the provided crafting context. Use every ingredient and respect the selected technique. Ingredient quantities represent how much material is consumed in the recipe. Keep the generated item internally consistent with the source materials, their attributes, effects, rarity, and the technique's style. Context JSON: %s. Language: %s.",
			string(rawContext),
			request.Language,
		),
		Language: request.Language,
	})
}
