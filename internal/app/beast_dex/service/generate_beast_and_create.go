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

	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	attributeIDs, err := resolver.ResolveIDs(generated.BeastDex.Attributes)
	if err != nil {
		return nil, err
	}

	weaknessAttributeIDs, err := resolver.ResolveIDs(generated.BeastDex.WeaknessAttributes)
	if err != nil {
		return nil, err
	}

	createRequest := &web.CreateBeastDexRequest{
		Name:                         generated.BeastDex.Name,
		Species:                      generated.BeastDex.Species,
		Rarity:                       generated.BeastDex.Rarity,
		Quality:                      generated.BeastDex.Quality,
		Description:                  generated.BeastDex.Description,
		BaseHP:                       generated.BeastDex.BaseHP,
		BaseEnergy:                   generated.BeastDex.BaseEnergy,
		BasePower:                    generated.BeastDex.BasePower,
		BaseResistance:               generated.BeastDex.BaseResistance,
		BaseSpeed:                    generated.BeastDex.BaseSpeed,
		BaseDefense:                  generated.BeastDex.BaseDefense,
		ExistingAttributeIDs:         attributeIDs,
		ExistingWeaknessAttributeIDs: weaknessAttributeIDs,
	}

	createdBeast, err := s.CreateBeastDex(createRequest)
	if err != nil {
		return nil, err
	}

	for _, skill := range generated.BeastDex.SkillDexes {
		beastDexID := createdBeast.ID
		skillAttributeIDs, err := resolver.ResolveIDs(skill.Attributes)
		if err != nil {
			return nil, err
		}

		skillDex := &domain.SkillDex{
			Name:        skill.Name,
			Description: skill.Description,
			Type:        skill.Type,
			Cost:        skill.Cost,
			Power:       skill.Power,
			BeastDexID:  &beastDexID,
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
