package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *ItemRecipeRepositoryImpl) GetItemRecipeByID(itemRecipeID uint) (*domain.ItemRecipe, error) {
	var itemRecipe domain.ItemRecipe

	if err := preloadItemRecipe(r.DB).First(&itemRecipe, itemRecipeID).Error; err != nil {
		return nil, err
	}

	return &itemRecipe, nil
}
