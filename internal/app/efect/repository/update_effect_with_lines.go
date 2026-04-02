package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *EffectRepositoryImpl) UpdateEffectWithLines(effect *domain.Effect, lines []domain.EffectLine, updateLines bool) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Effect{}).
			Where("id = ?", effect.ID).
			Updates(effect).Error; err != nil {
			return err
		}

		if !updateLines {
			return nil
		}

		for _, line := range lines {
			if line.ID == 0 {
				if err := tx.Create(&domain.EffectLine{
					EffectID:  effect.ID,
					Condition: line.Condition,
					Line:      line.Line,
				}).Error; err != nil {
					return err
				}
				continue
			}

			if err := tx.Model(&domain.EffectLine{}).
				Where("id = ? AND effect_id = ?", line.ID, effect.ID).
				Updates(map[string]any{
					"condition": line.Condition,
					"line":      line.Line,
				}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
