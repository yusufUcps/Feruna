package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) UpdateStorage(storage *domain.Storage) error {
	return r.DB.Model(&domain.Storage{}).
		Where("id = ?", storage.ID).
		Updates(map[string]interface{}{
			"user_id":     storage.UserID,
			"item_dex_id": storage.ItemDexID,
			"quantity":    storage.Quantity,
		}).Error
}
