package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) GetStorageByID(storageID uint) (*domain.Storage, error) {
	var storage domain.Storage

	if err := r.DB.Preload("ItemDex").First(&storage, storageID).Error; err != nil {
		return nil, err
	}

	return &storage, nil
}
