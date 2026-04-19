package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type StorageRepository interface {
	CreateStorage(storage *domain.Storage) error
	UpdateStorage(storage *domain.Storage) error
	UpdateStorageQuantity(storageID uint, quantity int) error
	UseStorage(storage *domain.Storage, history *domain.HistoryItems) error
	DeleteStorage(storageID uint) error
	GetStorageByID(storageID uint) (*domain.Storage, error)
	GetStorageByUserAndItem(userID uint, itemDexID uint) (*domain.Storage, error)
	GetAllStorage() ([]domain.Storage, error)
}

type StorageRepositoryImpl struct {
	DB *gorm.DB
}

func NewStorageRepository(db *gorm.DB) StorageRepository {
	return &StorageRepositoryImpl{
		DB: db,
	}
}
