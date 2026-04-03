package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) GetStorageByUserAndItem(userID uint, itemDexID uint) (*domain.Storage, error) {
	var storage domain.Storage

	if err := r.DB.Preload("ItemDex").
		Where("user_id = ? AND item_dex_id = ?", userID, itemDexID).
		First(&storage).Error; err != nil {
		return nil, err
	}

	return &storage, nil
}
