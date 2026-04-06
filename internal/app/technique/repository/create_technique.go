package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) CreateTechnique(technique *domain.Technique) error {
	return r.DB.Create(technique).Error
}
