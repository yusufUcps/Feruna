package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillRepositoryImpl) GetSkillByIDAndBeastID(skillID uint, beastID uint) (*domain.Skill, error) {
	var skill domain.Skill

	if err := r.DB.Preload("SkillDex").Where("id = ? AND beast_id = ?", skillID, beastID).First(&skill).Error; err != nil {
		return nil, err
	}

	return &skill, nil
}
