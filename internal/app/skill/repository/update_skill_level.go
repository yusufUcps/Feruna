package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillRepositoryImpl) UpdateSkillLevel(skillID uint, level int) error {
	return r.DB.Model(&domain.Skill{}).
		Where("id = ?", skillID).
		Update("level", level).Error
}
