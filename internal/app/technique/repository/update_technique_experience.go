package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) UpdateTechniqueExperience(techniqueID uint, experience int, level int) error {
	return r.DB.Model(&domain.Technique{}).
		Where("id = ?", techniqueID).
		Updates(map[string]any{
			"experience": experience,
			"level":      level,
		}).Error
}
