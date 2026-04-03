package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) DeleteStorage(storageID uint) error {
	return r.DB.Delete(&domain.Storage{}, storageID).Error
}
