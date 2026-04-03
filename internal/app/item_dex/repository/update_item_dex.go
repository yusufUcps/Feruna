package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *ItemDexRepositoryImpl) UpdateItemDex(itemDex *domain.ItemDex, attributeIDs *[]uint, effects *[]domain.ItemEffect) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.ItemDex{}).
			Where("id = ?", itemDex.ID).
			Updates(itemDex).Error; err != nil {
			return err
		}

		if attributeIDs != nil {
			attributes, err := loadAttributesByIDs(tx, *attributeIDs)
			if err != nil {
				return err
			}

			if err := tx.Model(itemDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		if effects != nil {
			if err := tx.Where("item_dex_id = ?", itemDex.ID).Delete(&domain.ItemEffect{}).Error; err != nil {
				return err
			}

			if len(*effects) > 0 {
				for i := range *effects {
					(*effects)[i].ItemDexID = itemDex.ID
				}

				if err := tx.Create(effects).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}
