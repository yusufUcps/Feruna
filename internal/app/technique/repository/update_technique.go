package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) UpdateTechnique(technique *domain.Technique) error {
	return r.DB.Model(&domain.Technique{}).Where("id = ?", technique.ID).Updates(technique).Error
}
