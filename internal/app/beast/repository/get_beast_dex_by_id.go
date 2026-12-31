package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) GetBeastDexByID(beastDexID uint) (*domain.BeastDex, error) {
	var beastDex domain.BeastDex

	if err := r.DB.
		Preload("Attributes").
		Preload("WeaknessAttributes").
		Preload("SkillDexes").
		First(&beastDex, beastDexID).Error; err != nil {
		return nil, err
	}

	return &beastDex, nil
}
