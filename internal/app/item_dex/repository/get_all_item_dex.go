package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *ItemDexRepositoryImpl) GetAllItemDex() ([]domain.ItemDex, error) {
	var itemDexes []domain.ItemDex

	if err := r.DB.
		Preload("Attributes").
		Preload("Effects").
		Preload("Effects.SkillDex").
		Preload("Effects.SkillDex.Attributes").
		Preload("Effects.SkillDex.Effects").
		Find(&itemDexes).Error; err != nil {
		return nil, err
	}

	return itemDexes, nil
}
