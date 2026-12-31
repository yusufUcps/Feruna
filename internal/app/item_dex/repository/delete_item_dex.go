package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *ItemDexRepositoryImpl) DeleteItemDex(itemDexID uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		itemDex := domain.ItemDex{ID: itemDexID}

		if err := tx.Model(&itemDex).Association("Attributes").Clear(); err != nil {
			return err
		}

		if err := tx.Where("item_dex_id = ?", itemDexID).Delete(&domain.ItemEffect{}).Error; err != nil {
			return err
		}

		return tx.Delete(&domain.ItemDex{}, itemDexID).Error
	})
}
