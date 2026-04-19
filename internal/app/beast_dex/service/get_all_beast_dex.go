package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *BeastDexServiceImpl) GetAllBeastDex() ([]domain.BeastDex, error) {
	return s.BeastDexRepository.GetAllBeastDex()
}
