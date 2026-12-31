package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueDexRepositoryImpl) GetAllTechniqueDex() ([]domain.TechniqueDex, error) {
	var techniqueDexes []domain.TechniqueDex

	if err := r.DB.Preload("Attributes").Find(&techniqueDexes).Error; err != nil {
		return nil, err
	}

	return techniqueDexes, nil
}
