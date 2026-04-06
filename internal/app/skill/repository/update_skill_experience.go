package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillRepositoryImpl) UpdateSkillExperience(skillID uint, experience int, level int) error {
	return r.DB.Model(&domain.Skill{}).
		Where("id = ?", skillID).
		Updates(map[string]any{
			"experience": experience,
			"level":      level,
		}).Error
}
