package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *StorageServiceImpl) UseStorage(storageID uint, request *web.UseStorageItemRequest) (*domain.Storage, error) {
	existingStorage, err := s.StorageRepository.GetStorageByID(storageID)
	if err != nil {
		return nil, err
	}

	if request.Quantity > existingStorage.Quantity {
		return nil, fmt.Errorf("insufficient item quantity in storage")
	}

	existingStorage.Quantity -= request.Quantity

	message := request.Message
	if message == "" {
		message = fmt.Sprintf("used %d x %s", request.Quantity, existingStorage.ItemDex.Name)
	}

	history := &domain.HistoryItems{
		StorageID: existingStorage.ID,
		Message:   message,
		Action:    "used",
		Quantity:  request.Quantity,
	}

	if err := s.StorageRepository.UseStorage(&domain.Storage{
		ID:        existingStorage.ID,
		UserID:    existingStorage.UserID,
		ItemDexID: existingStorage.ItemDexID,
		Quantity:  existingStorage.Quantity,
	}, history); err != nil {
		return nil, err
	}

	return s.StorageRepository.GetStorageByID(storageID)
}
