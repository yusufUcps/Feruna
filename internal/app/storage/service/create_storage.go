package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"gorm.io/gorm"
)

func (s *StorageServiceImpl) CreateStorage(request *web.CreateStorageRequest) (*domain.Storage, error) {
	_, err := s.StorageRepository.GetStorageByUserAndItem(request.UserID, request.ItemDexID)
	if err == nil {
		return nil, fmt.Errorf("storage for this user and item already exists")
	}

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	storage := &domain.Storage{
		UserID:    request.UserID,
		ItemDexID: request.ItemDexID,
		Quantity:  request.Quantity,
	}

	if err := s.StorageRepository.CreateStorage(storage); err != nil {
		return nil, err
	}

	return s.StorageRepository.GetStorageByID(storage.ID)
}
