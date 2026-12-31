package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueDexRepositoryImpl) DeleteTechniqueDex(techniqueDexID uint) error {
	return r.DB.Delete(&domain.TechniqueDex{}, techniqueDexID).Error
}
