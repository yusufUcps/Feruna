package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *StorageServiceImpl) GetStorageByID(storageID uint) (*domain.Storage, error) {
	return s.StorageRepository.GetStorageByID(storageID)
}
