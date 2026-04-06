package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) DeleteTechnique(techniqueID uint) error {
	return r.DB.Delete(&domain.Technique{}, techniqueID).Error
}
