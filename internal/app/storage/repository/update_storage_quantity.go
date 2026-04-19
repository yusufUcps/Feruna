package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) UpdateStorageQuantity(storageID uint, quantity int) error {
	return r.DB.Model(&domain.Storage{}).
		Where("id = ?", storageID).
		Update("quantity", quantity).Error
}
