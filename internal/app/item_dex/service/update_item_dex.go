package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *ItemDexServiceImpl) UpdateItemDex(itemDexID uint, request *web.UpdateItemDexRequest) (*domain.ItemDex, error) {
	existingItemDex, err := s.ItemDexRepository.GetItemDexByID(itemDexID)
	if err != nil {
		return nil, err
	}

	if request.Image != nil {
		existingItemDex.Image = *request.Image
	}
	if request.Name != nil {
		existingItemDex.Name = *request.Name
	}
	if request.Description != nil {
		existingItemDex.Description = *request.Description
	}
	if request.Type != nil {
		existingItemDex.Type = *request.Type
	}
	if request.Rarity != nil {
		existingItemDex.Rarity = *request.Rarity
	}

	var effects *[]domain.ItemEffect
	if request.Effects != nil {
		mappedEffects := mapCreateItemEffects(*request.Effects)
		effects = &mappedEffects
	}

	if err := s.ItemDexRepository.UpdateItemDex(&domain.ItemDex{
		ID:          existingItemDex.ID,
		Image:       existingItemDex.Image,
		Name:        existingItemDex.Name,
		Description: existingItemDex.Description,
		Type:        existingItemDex.Type,
		Rarity:      existingItemDex.Rarity,
	}, request.AttributeIDs, effects); err != nil {
		return nil, err
	}

	return s.ItemDexRepository.GetItemDexByID(itemDexID)
}
