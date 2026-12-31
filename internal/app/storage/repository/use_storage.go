package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *StorageRepositoryImpl) UseStorage(storage *domain.Storage, history *domain.HistoryItems) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Storage{}).
			Where("id = ?", storage.ID).
			Updates(map[string]interface{}{
				"user_id":     storage.UserID,
				"item_dex_id": storage.ItemDexID,
				"quantity":    storage.Quantity,
			}).Error; err != nil {
			return err
		}

		if err := tx.Create(history).Error; err != nil {
			return err
		}

		return nil
	})
}
