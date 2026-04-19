package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastDexRepositoryImpl) GetAllBeastDex() ([]domain.BeastDex, error) {
	var beastDexes []domain.BeastDex

	if err := r.DB.
		Preload("Attributes").
		Preload("WeaknessAttributes").
		Preload("SkillDexes.Attributes").
		Preload("SkillDexes.Effects").
		Preload("SkillDexes.Effects.EffectLines").
		Find(&beastDexes).Error; err != nil {
		return nil, err
	}

	return beastDexes, nil
}
