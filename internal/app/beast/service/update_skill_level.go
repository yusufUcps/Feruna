package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateSkillLevel(accountID uint, beastID uint, skillID uint, request *web.UpdateSkillLevelRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	skill, err := s.SkillRepository.GetSkillByIDAndBeastID(skillID, beast.ID)
	if err != nil {
		return nil, err
	}

	if err := s.SkillRepository.UpdateSkillLevel(skill.ID, request.Level); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
