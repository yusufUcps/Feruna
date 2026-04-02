package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillDexRepositoryImpl) DeleteSkillDex(skillDexID uint) error {
	return r.DB.Delete(&domain.SkillDex{}, skillDexID).Error
}
