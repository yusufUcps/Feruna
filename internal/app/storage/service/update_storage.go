package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"gorm.io/gorm"
)

func (s *StorageServiceImpl) UpdateStorage(storageID uint, request *web.UpdateStorageRequest) (*domain.Storage, error) {
	existingStorage, err := s.StorageRepository.GetStorageByID(storageID)
	if err != nil {
		return nil, err
	}

	if request.UserID != nil {
		existingStorage.UserID = *request.UserID
	}
	if request.ItemDexID != nil {
		existingStorage.ItemDexID = *request.ItemDexID
	}
	if request.Quantity != nil {
		existingStorage.Quantity = *request.Quantity
	}

	duplicateStorage, err := s.StorageRepository.GetStorageByUserAndItem(existingStorage.UserID, existingStorage.ItemDexID)
	if err == nil && duplicateStorage.ID != storageID {
		return nil, fmt.Errorf("storage for this user and item already exists")
	}

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err := s.StorageRepository.UpdateStorage(&domain.Storage{
		ID:        existingStorage.ID,
		UserID:    existingStorage.UserID,
		ItemDexID: existingStorage.ItemDexID,
		Quantity:  existingStorage.Quantity,
	}); err != nil {
		return nil, err
	}

	return s.StorageRepository.GetStorageByID(storageID)
}
