package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) UpdateBeast(beast *domain.Beast) error {
	return r.DB.Model(&domain.Beast{}).Where("id = ?", beast.ID).Updates(beast).Error
}
