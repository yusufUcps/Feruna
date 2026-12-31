package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillRepositoryImpl) GetSkillDexesByBeastDexID(beastDexID uint) ([]domain.SkillDex, error) {
	var skillDexes []domain.SkillDex

	if err := r.DB.
		Preload("Attributes").
		Preload("Effects").
		Where("beast_dex_id = ?", beastDexID).
		Find(&skillDexes).Error; err != nil {
		return nil, err
	}

	return skillDexes, nil
}
