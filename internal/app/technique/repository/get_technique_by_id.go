package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) GetTechniqueByID(techniqueID uint) (*domain.Technique, error) {
	var technique domain.Technique

	if err := preloadTechnique(r.DB).First(&technique, techniqueID).Error; err != nil {
		return nil, err
	}

	return &technique, nil
}
