package service

import (
	skillservice "github.com/yusufUcps/Feruna/internal/app/skill/service"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateSkillExperience(accountID uint, beastID uint, skillID uint, request *web.UpdateSkillExperienceRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	skill, err := s.SkillRepository.GetSkillByIDAndBeastID(skillID, beast.ID)
	if err != nil {
		return nil, err
	}

	level := skillservice.CalculateLevelFromExperience(request.Experience)
	if err := s.SkillRepository.UpdateSkillExperience(skill.ID, request.Experience, level); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
