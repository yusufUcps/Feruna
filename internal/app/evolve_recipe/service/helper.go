package service

import (
	"fmt"

	evolveRecipeRepository "github.com/yusufUcps/Feruna/internal/app/evolve_recipe/repository"
	skillservice "github.com/yusufUcps/Feruna/internal/app/skill/service"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func buildEvolveRecipeDescription(fromBeast *domain.Beast, evolvedName string, items []web.GenerateEvolveRecipeItemRequest, itemByDex map[uint]web.GenerateEvolveRecipeOpenAIItem, influenceSummary string) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		selected := itemByDex[item.ItemDexID]
		parts = append(parts, fmt.Sprintf("%d x %s", item.Quantity, selected.Name))
	}

	itemText := ""
	for i, part := range parts {
		if i > 0 {
			itemText += ", "
		}
		itemText += part
	}

	return fmt.Sprintf(
		"Resep evolusi untuk mengubah %s menjadi %s menggunakan item %s. Resep ini dibentuk dari detail beast asal, kemampuan yang sudah dimilikinya, serta mutasi yang dipicu oleh item-item evolusi terpilih. Hasil evolusi dapat dipengaruhi oleh dominasi unsur, fungsi item, perubahan spesies, perubahan bentuk tubuh, atau fusi dengan perlengkapan seperti senjata, armor, relik, dan alat. %s",
		fromBeast.Name,
		evolvedName,
		itemText,
		influenceSummary,
	)
}

func mapGeneratedSkills(resolver *attributeResolver, generated []domain.SkillDex) ([]evolveRecipeRepository.GeneratedSkillSpec, error) {
	result := make([]evolveRecipeRepository.GeneratedSkillSpec, 0, len(generated))

	for _, skill := range generated {
		attributeIDs, err := resolver.ResolveIDs(skill.Attributes)
		if err != nil {
			return nil, err
		}

		spec := evolveRecipeRepository.GeneratedSkillSpec{
			SkillDex: domain.SkillDex{
				Name:        skill.Name,
				Description: skill.Description,
				Type:        skill.Type,
				Cost:        skill.Cost,
				Power:       skill.Power,
			},
			AttributeIDs: attributeIDs,
			Effects:      make([]domain.Effect, 0, len(skill.Effects)),
			EffectLines:  make([][]domain.EffectLine, 0, len(skill.Effects)),
		}

		for _, generatedEffect := range skill.Effects {
			lines := make([]domain.EffectLine, 0, len(generatedEffect.EffectLines))
			for _, generatedLine := range generatedEffect.EffectLines {
				lines = append(lines, domain.EffectLine{
					Condition: generatedLine.Condition,
					Line:      generatedLine.Line,
				})
			}

			spec.Effects = append(spec.Effects, domain.Effect{
				Name:        generatedEffect.Name,
				Description: generatedEffect.Description,
				Type:        generatedEffect.Type,
				Stat:        generatedEffect.Stat,
				Change:      generatedEffect.Change,
				Prob:        generatedEffect.Prob,
				Time:        generatedEffect.Time,
			})
			spec.EffectLines = append(spec.EffectLines, lines)
		}

		result = append(result, spec)
	}

	return result, nil
}

func buildOwnedSkillsFromGenerated(generated []evolveRecipeRepository.GeneratedSkillSpec) []domain.Skill {
	skillDexes := make([]domain.SkillDex, 0, len(generated))
	for _, skill := range generated {
		skillDexes = append(skillDexes, skill.SkillDex)
	}

	return skillservice.BuildOwnedSkills(skillDexes)
}
