package repository

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func preloadEvolveRecipe(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Creator").
		Preload("Beast").
		Preload("Beast.BeastDex").
		Preload("Beast.BeastDex.Attributes").
		Preload("Beast.BeastDex.WeaknessAttributes").
		Preload("Beast.Skills").
		Preload("Beast.Skills.SkillDex").
		Preload("Beast.Skills.SkillDex.Attributes").
		Preload("Beast.Skills.SkillDex.Effects").
		Preload("Beast.Skills.SkillDex.Effects.EffectLines").
		Preload("FromDex").
		Preload("FromDex.Attributes").
		Preload("FromDex.WeaknessAttributes").
		Preload("FromDex.SkillDexes.Attributes").
		Preload("FromDex.SkillDexes.Effects").
		Preload("FromDex.SkillDexes.Effects.EffectLines").
		Preload("ToDex").
		Preload("ToDex.Attributes").
		Preload("ToDex.WeaknessAttributes").
		Preload("ToDex.SkillDexes.Attributes").
		Preload("ToDex.SkillDexes.Effects").
		Preload("ToDex.SkillDexes.Effects.EffectLines").
		Preload("Items").
		Preload("Items.ItemDex").
		Preload("Items.ItemDex.Attributes").
		Preload("Items.ItemDex.Effects").
		Preload("Items.ItemDex.Effects.SkillDex")
}

func loadAttributesByIDs(tx *gorm.DB, attributeIDs []uint) ([]domain.Attribute, error) {
	if len(attributeIDs) == 0 {
		return nil, nil
	}

	uniqueIDs := make([]uint, 0, len(attributeIDs))
	seen := make(map[uint]struct{}, len(attributeIDs))
	for _, id := range attributeIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	var attributes []domain.Attribute
	if err := tx.Where("id IN ?", uniqueIDs).Find(&attributes).Error; err != nil {
		return nil, err
	}

	if len(attributes) != len(uniqueIDs) {
		return nil, fmt.Errorf("one or more attributes not found")
	}

	return attributes, nil
}
