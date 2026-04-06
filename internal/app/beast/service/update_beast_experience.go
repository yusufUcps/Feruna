package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateBeastExperience(accountID uint, beastID uint, request *web.UpdateBeastExperienceRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	level := calculateLevelFromExperience(request.Experience)
	if err := s.BeastRepository.UpdateBeastExperience(beast.ID, request.Experience, level); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
