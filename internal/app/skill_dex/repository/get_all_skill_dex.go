package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillDexRepositoryImpl) GetAllSkillDex() ([]domain.SkillDex, error) {
	var skillDexes []domain.SkillDex

	if err := r.DB.Preload("Attributes").Preload("Effects").Find(&skillDexes).Error; err != nil {
		return nil, err
	}

	return skillDexes, nil
}
