package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type GeneratedSkillSpec struct {
	SkillDex     domain.SkillDex
	AttributeIDs []uint
	Effects      []domain.Effect
	EffectLines  [][]domain.EffectLine
}

type CreateGeneratedEvolveRecipeParams struct {
	ToDex                *domain.BeastDex
	AttributeIDs         []uint
	WeaknessAttributeIDs []uint
	SkillSpecs           []GeneratedSkillSpec
	Recipe               *domain.EvolveRecipe
	Items                []domain.EvolveItem
	BeastUpdate          *domain.Beast
	OwnedSkills          []domain.Skill
	ConsumedStorages     []domain.Storage
	ConsumedHistories    []domain.HistoryItems
}

type EvolveRecipeRepository interface {
	CreateGeneratedEvolveRecipe(params *CreateGeneratedEvolveRecipeParams) error
	GetEvolveRecipeByID(evolveRecipeID uint) (*domain.EvolveRecipe, error)
}

type EvolveRecipeRepositoryImpl struct {
	DB *gorm.DB
}

func NewEvolveRecipeRepository(db *gorm.DB) EvolveRecipeRepository {
	return &EvolveRecipeRepositoryImpl{
		DB: db,
	}
}
