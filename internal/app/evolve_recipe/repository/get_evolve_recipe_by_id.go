package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *EvolveRecipeRepositoryImpl) GetEvolveRecipeByID(evolveRecipeID uint) (*domain.EvolveRecipe, error) {
	var evolveRecipe domain.EvolveRecipe

	if err := preloadEvolveRecipe(r.DB).First(&evolveRecipe, evolveRecipeID).Error; err != nil {
		return nil, err
	}

	return &evolveRecipe, nil
}
