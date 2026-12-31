package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type BeastDexRepository interface {
	CreateBeastDex(beastDex *domain.BeastDex, attributeIDs []uint, weaknessAttributeIDs []uint) error
	GetBeastDexByID(beastDexID uint) (*domain.BeastDex, error)
	GetAllBeastDex() ([]domain.BeastDex, error)
}

type BeastDexRepositoryImpl struct {
	DB *gorm.DB
}

func NewBeastDexRepository(db *gorm.DB) BeastDexRepository {
	return &BeastDexRepositoryImpl{
		DB: db,
	}
}
