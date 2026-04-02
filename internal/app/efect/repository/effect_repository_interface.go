package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type EffectRepository interface {
	CreateEffectWithLines(effect *domain.Effect, lines []domain.EffectLine) error
	UpdateEffectWithLines(effect *domain.Effect, lines []domain.EffectLine, updateLines bool) error
	GetEffectByID(effectID uint) (*domain.Effect, error)
}

type EffectRepositoryImpl struct {
	DB *gorm.DB
}

func NewEffectRepository(db *gorm.DB) EffectRepository {
	return &EffectRepositoryImpl{
		DB: db,
	}
}
