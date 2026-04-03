package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *ItemDexRepositoryImpl) CreateItemDex(itemDex *domain.ItemDex, attributeIDs []uint, effects []domain.ItemEffect) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(itemDex).Error; err != nil {
			return err
		}

		if len(effects) > 0 {
			for i := range effects {
				effects[i].ItemDexID = itemDex.ID
			}

			if err := tx.Create(&effects).Error; err != nil {
				return err
			}
		}

		attributes, err := loadAttributesByIDs(tx, attributeIDs)
		if err != nil {
			return err
		}

		if len(attributeIDs) > 0 {
			if err := tx.Model(itemDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		return nil
	})
}
