package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *EvolveRecipeServiceImpl) GetEvolveRecipeByID(evolveRecipeID uint) (*domain.EvolveRecipe, error) {
	return s.EvolveRecipeRepository.GetEvolveRecipeByID(evolveRecipeID)
}
