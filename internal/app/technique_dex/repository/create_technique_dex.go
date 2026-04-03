package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *TechniqueDexRepositoryImpl) CreateTechniqueDex(techniqueDex *domain.TechniqueDex, attributeIDs []uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(techniqueDex).Error; err != nil {
			return err
		}

		attributes, err := loadAttributesByIDs(tx, attributeIDs)
		if err != nil {
			return err
		}

		if len(attributeIDs) > 0 {
			if err := tx.Model(techniqueDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		return nil
	})
}
