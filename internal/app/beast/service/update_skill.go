package service

import (
	skillservice "github.com/yusufUcps/Feruna/internal/app/skill/service"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) UpdateSkill(accountID uint, beastID uint, skillID uint, request *web.UpdateOwnedSkillRequest) (*domain.Beast, error) {
	beast, err := s.getOwnedBeast(accountID, beastID)
	if err != nil {
		return nil, err
	}

	skill, err := s.SkillRepository.GetSkillByIDAndBeastID(skillID, beast.ID)
	if err != nil {
		return nil, err
	}

	if request.SkillDexID != nil {
		skillDex, err := s.SkillRepository.GetSkillDexByID(*request.SkillDexID)
		if err != nil {
			return nil, err
		}

		skill.SkillDexID = skillDex.ID
		skill.Name = skillDex.Name
		skill.Description = skillDex.Description
		skill.Type = skillDex.Type
		skill.Cost = skillDex.Cost
		skill.Power = skillDex.Power
	}

	skillservice.ApplyOwnedSkillUpdates(skill, request)

	if err := s.SkillRepository.UpdateSkill(skill); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beastID)
}
