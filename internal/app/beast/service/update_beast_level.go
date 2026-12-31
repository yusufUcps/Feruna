package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateBeastLevel(accountID uint, beastID uint, request *web.UpdateBeastLevelRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	if err := s.BeastRepository.UpdateBeastLevel(beast.ID, request.Level); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
