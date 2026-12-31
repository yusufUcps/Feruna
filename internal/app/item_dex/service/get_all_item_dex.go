package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *ItemDexServiceImpl) GetAllItemDex() ([]domain.ItemDex, error) {
	return s.ItemDexRepository.GetAllItemDex()
}
