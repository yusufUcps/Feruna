package service

import (
	"context"
	"strings"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *ItemDexServiceImpl) GenerateItemAndCreate(ctx context.Context, request *web.GenerateItemRequest) (*web.GenerateItemResponse, error) {
	generated, err := s.OpenAI.GenerateItem(ctx, *request)
	if err != nil {
		return nil, err
	}

	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	createdSkillDexes := make([]domain.SkillDex, 0, len(generated.SkillDexes))
	createdSkillByName := make(map[string]domain.SkillDex, len(generated.SkillDexes))
	for _, generatedSkill := range generated.SkillDexes {
		skillAttributeIDs, err := resolver.ResolveIDs(generatedSkill.Attributes)
		if err != nil {
			return nil, err
		}

		skillDex := &domain.SkillDex{
			Name:        generatedSkill.Name,
			Description: generatedSkill.Description,
			Type:        generatedSkill.Type,
			Cost:        generatedSkill.Cost,
			Power:       generatedSkill.Power,
		}

		if err := s.SkillDexRepository.CreateSkillDex(skillDex, skillAttributeIDs); err != nil {
			return nil, err
		}

		for _, generatedEffect := range generatedSkill.Effects {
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

		createdSkill, err := s.SkillDexRepository.GetSkillDexByID(skillDex.ID)
		if err != nil {
			return nil, err
		}

		createdSkillDexes = append(createdSkillDexes, *createdSkill)
		createdSkillByName[normalizeSkillName(createdSkill.Name)] = *createdSkill
	}

	refreshedSkillDexes := make([]domain.SkillDex, 0, len(createdSkillDexes))
	for _, createdSkill := range createdSkillDexes {
		refreshedSkill, err := s.SkillDexRepository.GetSkillDexByID(createdSkill.ID)
		if err != nil {
			return nil, err
		}
		refreshedSkillDexes = append(refreshedSkillDexes, *refreshedSkill)
	}

	attributeIDs, err := resolver.ResolveIDs(generated.ItemDex.Attributes)
	if err != nil {
		return nil, err
	}

	effects := make([]domain.ItemEffect, 0, len(generated.ItemDex.Effects))
	for _, generatedEffect := range generated.ItemDex.Effects {
		effect := domain.ItemEffect{
			Stat:      normalizeGeneratedItemStat(generatedEffect.Stat),
			Bonus:     generatedEffect.Bonus,
			SkillProb: generatedEffect.SkillProb,
		}

		if effect.Stat == "none" {
			effect.Stat = ""
			effect.Bonus = 0
		}

		skillNameKey := normalizeSkillName(generatedEffect.SkillName)
		if skillNameKey != "" {
			if skill, ok := createdSkillByName[skillNameKey]; ok {
				effect.SkillDexID = skill.ID
			}
		}

		if effect.SkillDexID == 0 {
			effect.SkillProb = 0
		}

		if effect.Stat == "" && effect.SkillDexID == 0 {
			effect.Stat = "power"
			effect.Bonus = 5
		}

		effects = append(effects, effect)
	}

	itemDex := &domain.ItemDex{
		Image:       generated.ItemDex.Image,
		Name:        generated.ItemDex.Name,
		Description: generated.Description,
		Type:        generated.ItemDex.Type,
		Rarity:      generated.ItemDex.Rarity,
	}

	if err := s.ItemDexRepository.CreateItemDex(itemDex, attributeIDs, effects); err != nil {
		return nil, err
	}

	createdItemWithRelations, err := s.ItemDexRepository.GetItemDexByID(itemDex.ID)
	if err != nil {
		return nil, err
	}

	generated.ItemDex = web.GeneratedItemDex{
		ID:          createdItemWithRelations.ID,
		Image:       createdItemWithRelations.Image,
		Name:        createdItemWithRelations.Name,
		Description: createdItemWithRelations.Description,
		Type:        createdItemWithRelations.Type,
		Rarity:      createdItemWithRelations.Rarity,
		Attributes:  createdItemWithRelations.Attributes,
		Effects:     mapCreatedItemEffects(createdItemWithRelations.Effects, createdSkillByName),
	}
	generated.Description = createdItemWithRelations.Description
	generated.SkillDexes = refreshedSkillDexes

	return generated, nil
}

func normalizeSkillName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func normalizeGeneratedItemStat(stat string) string {
	switch normalizeSkillName(stat) {
	case "hp", "energy", "power", "resistance", "speed", "defense":
		return normalizeSkillName(stat)
	default:
		return "none"
	}
}

func mapCreatedItemEffects(effects []domain.ItemEffect, skillByName map[string]domain.SkillDex) []web.GeneratedItemEffect {
	skillByID := make(map[uint]string, len(skillByName))
	for _, skill := range skillByName {
		skillByID[skill.ID] = skill.Name
	}

	result := make([]web.GeneratedItemEffect, 0, len(effects))
	for _, effect := range effects {
		result = append(result, web.GeneratedItemEffect{
			Stat:      effect.Stat,
			Bonus:     effect.Bonus,
			SkillName: skillByID[effect.SkillDexID],
			SkillProb: effect.SkillProb,
		})
	}

	return result
}
