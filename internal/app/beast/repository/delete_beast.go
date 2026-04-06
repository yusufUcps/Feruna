package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) DeleteBeast(beastID uint) error {
	return r.DB.Delete(&domain.Beast{}, beastID).Error
}
