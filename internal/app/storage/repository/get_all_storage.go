package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) GetAllStorage() ([]domain.Storage, error) {
	var storages []domain.Storage

	if err := r.DB.Preload("ItemDex").Find(&storages).Error; err != nil {
		return nil, err
	}

	return storages, nil
}
