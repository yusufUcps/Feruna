package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type CreateGeneratedItemRecipeParams struct {
	ItemDex           *domain.ItemDex
	AttributeIDs      []uint
	Effects           []domain.ItemEffect
	Recipe            *domain.ItemRecipe
	Ingredients       []domain.ItemIngredient
	ConsumedStorages  []domain.Storage
	ConsumedHistories []domain.HistoryItems
	ProducedStorage   *domain.Storage
	ProducedHistory   *domain.HistoryItems
}

type ItemRecipeRepository interface {
	CreateGeneratedItemRecipe(params *CreateGeneratedItemRecipeParams) error
	GetItemRecipeByID(itemRecipeID uint) (*domain.ItemRecipe, error)
}

type ItemRecipeRepositoryImpl struct {
	DB *gorm.DB
}

func NewItemRecipeRepository(db *gorm.DB) ItemRecipeRepository {
	return &ItemRecipeRepositoryImpl{
		DB: db,
	}
}
