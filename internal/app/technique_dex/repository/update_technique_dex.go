package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *TechniqueDexRepositoryImpl) UpdateTechniqueDex(techniqueDex *domain.TechniqueDex, attributeIDs *[]uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.TechniqueDex{}).
			Where("id = ?", techniqueDex.ID).
			Select("name", "description", "rank", "type", "item_types").
			Updates(techniqueDex).Error; err != nil {
			return err
		}

		if attributeIDs != nil {
			attributes, err := loadAttributesByIDs(tx, *attributeIDs)
			if err != nil {
				return err
			}

			if err := tx.Model(techniqueDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		return nil
	})
}
