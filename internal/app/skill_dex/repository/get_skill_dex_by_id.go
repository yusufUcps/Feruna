package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillDexRepositoryImpl) GetSkillDexByID(skillDexID uint) (*domain.SkillDex, error) {
	var skillDex domain.SkillDex

	if err := r.DB.Preload("Attributes").Preload("Effects").First(&skillDex, skillDexID).Error; err != nil {
		return nil, err
	}

	return &skillDex, nil
}
