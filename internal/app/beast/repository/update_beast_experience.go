package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) UpdateBeastExperience(beastID uint, experience int, level int) error {
	return r.DB.Model(&domain.Beast{}).
		Where("id = ?", beastID).
		Updates(map[string]any{
			"experience": experience,
			"level":      level,
		}).Error
}
