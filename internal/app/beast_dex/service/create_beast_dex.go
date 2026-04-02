package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastDexServiceImpl) CreateBeastDex(request *web.CreateBeastDexRequest) (*domain.BeastDex, error) {
	attributeIDs := make([]uint, 0, len(request.ExistingAttributeIDs)+len(request.Attributes))
	attributeIDs = append(attributeIDs, request.ExistingAttributeIDs...)

	for _, attrRequest := range request.Attributes {
		isAvailable, err := s.AttributeRepository.CheckAttributeNameAvailable(attrRequest.Name)
		if err != nil {
			return nil, err
		}
		if !isAvailable {
			return nil, fmt.Errorf("attribute name already exists")
		}

		attribute := &domain.Attribute{
			Name:        attrRequest.Name,
			Description: attrRequest.Description,
		}

		if err := s.AttributeRepository.CreateAttribute(attribute); err != nil {
			return nil, err
		}

		attributeIDs = append(attributeIDs, attribute.ID)
	}

	beastDex := &domain.BeastDex{
		Name:           request.Name,
		Species:        request.Species,
		Rarity:         request.Rarity,
		Quality:        request.Quality,
		Description:    request.Description,
		BaseHP:         request.BaseHP,
		BaseEnergy:     request.BaseEnergy,
		BasePower:      request.BasePower,
		BaseResistance: request.BaseResistance,
		BaseSpeed:      request.BaseSpeed,
		BaseDefense:    request.BaseDefense,
	}

	if err := s.BeastDexRepository.CreateBeastDex(beastDex, attributeIDs); err != nil {
		return nil, err
	}

	for _, skillRequest := range request.SkillDexes {
		skillAttributeIDs := skillRequest.AttributeIDs
		if len(skillAttributeIDs) == 0 && len(attributeIDs) > 0 {
			skillAttributeIDs = append(skillAttributeIDs, attributeIDs...)
		}

		skillDex := &domain.SkillDex{
			Name:        skillRequest.Name,
			Description: skillRequest.Description,
			Type:        skillRequest.Type,
			Cost:        skillRequest.Cost,
			Power:       skillRequest.Power,
			BeastDexID:  beastDex.ID,
		}

		if err := s.SkillDexRepository.CreateSkillDex(skillDex, skillAttributeIDs); err != nil {
			return nil, err
		}
	}

	return s.BeastDexRepository.GetBeastDexByID(beastDex.ID)
}
