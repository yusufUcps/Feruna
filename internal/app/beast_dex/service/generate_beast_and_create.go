package service

import (
	"context"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastDexServiceImpl) GenerateBeastAndCreate(ctx context.Context, request *web.GenerateBeastRequest) (*web.GenerateBeastResponse, error) {
	generated, err := s.OpenAI.GenerateBeast(ctx, *request)
	if err != nil {
		return nil, err
	}

	attributeIDs := make([]uint, 0, len(generated.BeastDex.Attributes))
	attributeIDByName := make(map[string]uint, len(generated.BeastDex.Attributes))

	for _, attr := range generated.BeastDex.Attributes {
		key := normalizeAttributeKey(attr.Name)
		if key == "" {
			continue
		}
		if _, exists := attributeIDByName[key]; exists {
			continue
		}

		isAvailable, err := s.AttributeRepository.CheckAttributeNameAvailable(attr.Name)
		if err != nil {
			return nil, err
		}

		if isAvailable {
			newAttr := &domain.Attribute{
				Name:        attr.Name,
				Description: attr.Description,
			}
			if err := s.AttributeRepository.CreateAttribute(newAttr); err != nil {
				return nil, err
			}

			attributeIDByName[key] = newAttr.ID
			attributeIDs = append(attributeIDs, newAttr.ID)
			continue
		}

		existingAttr, err := s.AttributeRepository.GetAttributeByName(attr.Name)
		if err != nil {
			return nil, err
		}

		attributeIDByName[key] = existingAttr.ID
		attributeIDs = append(attributeIDs, existingAttr.ID)
	}

	createRequest := &web.CreateBeastDexRequest{
		Name:                 generated.BeastDex.Name,
		Species:              generated.BeastDex.Species,
		Rarity:               generated.BeastDex.Rarity,
		Quality:              generated.BeastDex.Quality,
		Description:          generated.BeastDex.Description,
		BaseHP:               generated.BeastDex.BaseHP,
		BaseEnergy:           generated.BeastDex.BaseEnergy,
		BasePower:            generated.BeastDex.BasePower,
		BaseResistance:       generated.BeastDex.BaseResistance,
		BaseSpeed:            generated.BeastDex.BaseSpeed,
		BaseDefense:          generated.BeastDex.BaseDefense,
		ExistingAttributeIDs: attributeIDs,
	}

	createdBeast, err := s.CreateBeastDex(createRequest)
	if err != nil {
		return nil, err
	}

	for _, skill := range generated.BeastDex.SkillDexes {
		skillAttributeIDs := make([]uint, 0, len(skill.Attributes))
		seenSkillAttr := make(map[uint]struct{}, len(skill.Attributes))
		for _, skillAttr := range skill.Attributes {
			key := normalizeAttributeKey(skillAttr.Name)
			id, ok := attributeIDByName[key]
			if !ok {
				continue
			}
			if _, seen := seenSkillAttr[id]; seen {
				continue
			}
			seenSkillAttr[id] = struct{}{}
			skillAttributeIDs = append(skillAttributeIDs, id)
		}

		if len(skillAttributeIDs) == 0 && len(attributeIDs) > 0 {
			skillAttributeIDs = append(skillAttributeIDs, attributeIDs...)
		}

		skillDex := &domain.SkillDex{
			Name:        skill.Name,
			Description: skill.Description,
			Type:        skill.Type,
			Cost:        skill.Cost,
			Power:       skill.Power,
			BeastDexID:  createdBeast.ID,
		}

		if err := s.SkillDexRepository.CreateSkillDex(skillDex, skillAttributeIDs); err != nil {
			return nil, err
		}

		for _, generatedEffect := range skill.Effects {
			lines := make([]domain.EffectLine, 0, len(generatedEffect.EffectLines))
			for _, generatedLine := range generatedEffect.EffectLines {
				lines = append(lines, domain.EffectLine{
					Condition: generatedLine.Condition,
					Line:      generatedLine.Line,
				})
			}

			effect := &domain.Effect{
				SkillDexID:  skillDex.ID,
				Name:        generatedEffect.Name,
				Description: generatedEffect.Description,
				Type:        generatedEffect.Type,
				Stat:        generatedEffect.Stat,
				Change:      generatedEffect.Change,
				Prob:        generatedEffect.Prob,
				Time:        generatedEffect.Time,
			}

			if err := s.EffectRepository.CreateEffectWithLines(effect, lines); err != nil {
				return nil, err
			}
		}
	}

	createdBeastWithRelations, err := s.BeastDexRepository.GetBeastDexByID(createdBeast.ID)
	if err != nil {
		return nil, err
	}

	generated.BeastDex = *createdBeastWithRelations
	return generated, nil
}
