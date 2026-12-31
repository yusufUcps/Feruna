package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func normalizeEvolveItems(requests []web.GenerateEvolveRecipeItemRequest) ([]web.GenerateEvolveRecipeItemRequest, error) {
	if len(requests) == 0 {
		return nil, fmt.Errorf("item list is required")
	}

	grouped := make(map[uint]int, len(requests))
	order := make([]uint, 0, len(requests))

	for _, item := range requests {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("item quantity must be greater than zero")
		}
		if _, exists := grouped[item.ItemDexID]; !exists {
			order = append(order, item.ItemDexID)
		}
		grouped[item.ItemDexID] += item.Quantity
	}

	normalized := make([]web.GenerateEvolveRecipeItemRequest, 0, len(order))
	for _, itemDexID := range order {
		normalized = append(normalized, web.GenerateEvolveRecipeItemRequest{
			ItemDexID: itemDexID,
			Quantity:  grouped[itemDexID],
		})
	}

	return normalized, nil
}
