package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func normalizeIngredientRequests(requests []web.GenerateItemRecipeIngredientRequest) ([]web.GenerateItemRecipeIngredientRequest, error) {
	if len(requests) == 0 {
		return nil, fmt.Errorf("ingredient list is required")
	}

	grouped := make(map[uint]int, len(requests))
	order := make([]uint, 0, len(requests))

	for _, ingredient := range requests {
		if ingredient.Quantity <= 0 {
			return nil, fmt.Errorf("ingredient quantity must be greater than zero")
		}

		if _, exists := grouped[ingredient.ItemDexID]; !exists {
			order = append(order, ingredient.ItemDexID)
		}
		grouped[ingredient.ItemDexID] += ingredient.Quantity
	}

	normalized := make([]web.GenerateItemRecipeIngredientRequest, 0, len(order))
	for _, itemDexID := range order {
		normalized = append(normalized, web.GenerateItemRecipeIngredientRequest{
			ItemDexID: itemDexID,
			Quantity:  grouped[itemDexID],
		})
	}

	return normalized, nil
}

func buildRecipeDescription(itemName string, techniqueName string, requests []web.GenerateItemRecipeIngredientRequest, ingredientByItemDexID map[uint]web.GenerateItemRecipeOpenAIIngredient) string {
	parts := make([]string, 0, len(requests))

	for _, request := range requests {
		ingredient := ingredientByItemDexID[request.ItemDexID]
		parts = append(parts, fmt.Sprintf("%d x %s", request.Quantity, ingredient.Name))
	}

	return fmt.Sprintf(
		"Resep untuk membuat %s menggunakan teknik %s dengan bahan %s. Resep ini dibuat dari kombinasi detail material terpilih dan karakteristik teknik yang digunakan saat proses crafting.",
		itemName,
		techniqueName,
		joinRecipeParts(parts),
	)
}

func joinRecipeParts(parts []string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += ", "
		}
		result += part
	}

	return result
}
