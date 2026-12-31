package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateBeast(accountID uint, beastID uint, request *web.UpdateBeastRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	applyBeastUpdates(beast, request)

	if err := s.BeastRepository.UpdateBeast(beast); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
