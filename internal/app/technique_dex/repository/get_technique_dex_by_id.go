package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueDexRepositoryImpl) GetTechniqueDexByID(techniqueDexID uint) (*domain.TechniqueDex, error) {
	var techniqueDex domain.TechniqueDex

	if err := r.DB.Preload("Attributes").First(&techniqueDex, techniqueDexID).Error; err != nil {
		return nil, err
	}

	return &techniqueDex, nil
}
