package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *BeastDexServiceImpl) GetBeastDexByID(beastDexID uint) (*domain.BeastDex, error) {
	return s.BeastDexRepository.GetBeastDexByID(beastDexID)
}
