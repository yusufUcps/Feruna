package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) UpdateTechniqueLevel(techniqueID uint, level int) error {
	return r.DB.Model(&domain.Technique{}).
		Where("id = ?", techniqueID).
		Update("level", level).Error
}
