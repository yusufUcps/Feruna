package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *ItemRecipeServiceImpl) GetItemRecipeByID(itemRecipeID uint) (*domain.ItemRecipe, error) {
	return s.ItemRecipeRepository.GetItemRecipeByID(itemRecipeID)
}
