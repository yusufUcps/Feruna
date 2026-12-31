package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *StorageServiceImpl) UpdateStorageQuantity(storageID uint, request *web.UpdateStorageQuantityRequest) (*domain.Storage, error) {
	existingStorage, err := s.StorageRepository.GetStorageByID(storageID)
	if err != nil {
		return nil, err
	}

	newQuantity := existingStorage.Quantity + request.Quantity
	if err := s.StorageRepository.UpdateStorageQuantity(storageID, newQuantity); err != nil {
		return nil, err
	}

	return s.StorageRepository.GetStorageByID(storageID)
}
