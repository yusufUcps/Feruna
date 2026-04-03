package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) CreateStorage(storage *domain.Storage) error {
	return r.DB.Create(storage).Error
}
