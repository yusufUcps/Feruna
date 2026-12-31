package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastDexServiceImpl) CreateBeastDex(request *web.CreateBeastDexRequest) (*domain.BeastDex, error) {
	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	attributeIDs := make([]uint, 0, len(request.ExistingAttributeIDs)+len(request.Attributes))
	attributeIDs = append(attributeIDs, request.ExistingAttributeIDs...)
	weaknessAttributeIDs := make([]uint, 0, len(request.ExistingWeaknessAttributeIDs)+len(request.WeaknessAttributes))
	weaknessAttributeIDs = append(weaknessAttributeIDs, request.ExistingWeaknessAttributeIDs...)

	for _, attrRequest := range request.Attributes {
		attribute, err := resolver.ResolveRequestAttribute(attrRequest)
		if err != nil {
			return nil, err
		}
		if attribute == nil {
			continue
		}
		attributeIDs = append(attributeIDs, attribute.ID)
	}

	for _, attrRequest := range request.WeaknessAttributes {
		attribute, err := resolver.ResolveRequestAttribute(attrRequest)
		if err != nil {
			return nil, err
		}
		if attribute == nil {
			continue
		}
		weaknessAttributeIDs = append(weaknessAttributeIDs, attribute.ID)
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

	if err := s.BeastDexRepository.CreateBeastDex(beastDex, attributeIDs, weaknessAttributeIDs); err != nil {
		return nil, err
	}

	for _, skillRequest := range request.SkillDexes {
		beastDexID := beastDex.ID
		skillAttributeIDs := skillRequest.AttributeIDs

		skillDex := &domain.SkillDex{
			Name:        skillRequest.Name,
			Description: skillRequest.Description,
			Type:        skillRequest.Type,
			Cost:        skillRequest.Cost,
			Power:       skillRequest.Power,
			BeastDexID:  &beastDexID,
		}

		if err := s.SkillDexRepository.CreateSkillDex(skillDex, skillAttributeIDs); err != nil {
			return nil, err
		}
	}

	return s.BeastDexRepository.GetBeastDexByID(beastDex.ID)
}
