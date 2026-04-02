package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *SkillDexServiceImpl) CreateSkillDex(request *web.CreateSkillDexRequest) (*domain.SkillDex, error) {
	skillDex := &domain.SkillDex{
		Name:        request.Name,
		Description: request.Description,
		Type:        request.Type,
		Cost:        request.Cost,
		Power:       request.Power,
		BeastDexID:  request.BeastDexID,
	}

	if err := s.SkillDexRepository.CreateSkillDex(skillDex, request.AttributeIDs); err != nil {
		return nil, err
	}

	return s.SkillDexRepository.GetSkillDexByID(skillDex.ID)
}
