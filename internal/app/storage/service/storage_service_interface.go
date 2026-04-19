package service

import (
	"github.com/yusufUcps/Feruna/internal/app/storage/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type StorageService interface {
	CreateStorage(request *web.CreateStorageRequest) (*domain.Storage, error)
	UpdateStorage(storageID uint, request *web.UpdateStorageRequest) (*domain.Storage, error)
	UpdateStorageQuantity(storageID uint, request *web.UpdateStorageQuantityRequest) (*domain.Storage, error)
	UseStorage(storageID uint, request *web.UseStorageItemRequest) (*domain.Storage, error)
	DeleteStorage(storageID uint) error
	GetStorageByID(storageID uint) (*domain.Storage, error)
	GetAllStorage() ([]domain.Storage, error)
}

type StorageServiceImpl struct {
	StorageRepository repository.StorageRepository
}

func NewStorageService(storageRepository repository.StorageRepository) StorageService {
	return &StorageServiceImpl{
		StorageRepository: storageRepository,
	}
}
