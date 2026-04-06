package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *SkillRepositoryImpl) UpdateSkill(skill *domain.Skill) error {
	return r.DB.Model(&domain.Skill{}).Where("id = ?", skill.ID).Updates(skill).Error
}
