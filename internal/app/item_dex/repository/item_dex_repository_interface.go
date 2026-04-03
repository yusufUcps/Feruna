package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type ItemDexRepository interface {
	CreateItemDex(itemDex *domain.ItemDex, attributeIDs []uint, effects []domain.ItemEffect) error
	UpdateItemDex(itemDex *domain.ItemDex, attributeIDs *[]uint, effects *[]domain.ItemEffect) error
	DeleteItemDex(itemDexID uint) error
	GetItemDexByID(itemDexID uint) (*domain.ItemDex, error)
	GetAllItemDex() ([]domain.ItemDex, error)
}

type ItemDexRepositoryImpl struct {
	DB *gorm.DB
}

func NewItemDexRepository(db *gorm.DB) ItemDexRepository {
	return &ItemDexRepositoryImpl{
		DB: db,
	}
}
