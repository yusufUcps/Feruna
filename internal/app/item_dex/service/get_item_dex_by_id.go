package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *ItemDexServiceImpl) GetItemDexByID(itemDexID uint) (*domain.ItemDex, error) {
	return s.ItemDexRepository.GetItemDexByID(itemDexID)
}
