package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *EffectRepositoryImpl) CreateEffectWithLines(effect *domain.Effect, lines []domain.EffectLine) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(effect).Error; err != nil {
			return err
		}

		if len(lines) > 0 {
			for i := range lines {
				lines[i].EffectID = effect.ID
			}

			if err := tx.Create(&lines).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
