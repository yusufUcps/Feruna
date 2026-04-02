package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *SkillDexServiceImpl) UpdateSkillDex(skillDexID uint, request *web.UpdateSkillDexRequest) (*domain.SkillDex, error) {
	existingSkillDex, err := s.SkillDexRepository.GetSkillDexByID(skillDexID)
	if err != nil {
		return nil, err
	}

	if request.Name != nil {
		existingSkillDex.Name = *request.Name
	}
	if request.Description != nil {
		existingSkillDex.Description = *request.Description
	}
	if request.Type != nil {
		existingSkillDex.Type = *request.Type
	}
	if request.Cost != nil {
		existingSkillDex.Cost = *request.Cost
	}
	if request.Power != nil {
		existingSkillDex.Power = *request.Power
	}
	if request.BeastDexID != nil {
		existingSkillDex.BeastDexID = *request.BeastDexID
	}

	if err := s.SkillDexRepository.UpdateSkillDex(&domain.SkillDex{
		ID:          existingSkillDex.ID,
		Name:        existingSkillDex.Name,
		Description: existingSkillDex.Description,
		Type:        existingSkillDex.Type,
		Cost:        existingSkillDex.Cost,
		Power:       existingSkillDex.Power,
		BeastDexID:  existingSkillDex.BeastDexID,
	}, request.AttributeIDs); err != nil {
		return nil, err
	}

	return s.SkillDexRepository.GetSkillDexByID(skillDexID)
}
