package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *ItemDexServiceImpl) CreateItemDex(request *web.CreateItemDexRequest) (*domain.ItemDex, error) {
	itemDex := &domain.ItemDex{
		Image:       request.Image,
		Name:        request.Name,
		Description: request.Description,
		Type:        request.Type,
		Rarity:      request.Rarity,
	}

	if err := s.ItemDexRepository.CreateItemDex(itemDex, request.AttributeIDs, mapCreateItemEffects(request.Effects)); err != nil {
		return nil, err
	}

	return s.ItemDexRepository.GetItemDexByID(itemDex.ID)
}
