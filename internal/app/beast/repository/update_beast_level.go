package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) UpdateBeastLevel(beastID uint, level int) error {
	return r.DB.Model(&domain.Beast{}).
		Where("id = ?", beastID).
		Update("level", level).Error
}
