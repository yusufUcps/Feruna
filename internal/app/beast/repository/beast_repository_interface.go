package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type BeastRepository interface {
	CreateBeastWithSkills(beast *domain.Beast, skills []domain.Skill) error
	UpdateBeast(beast *domain.Beast) error
	UpdateBeastExperience(beastID uint, experience int, level int) error
	UpdateBeastLevel(beastID uint, level int) error
	DeleteBeast(beastID uint) error
	GetBeastByID(beastID uint) (*domain.Beast, error)
	GetBeastsByUserID(userID uint) ([]domain.Beast, error)
	GetBeastDexByID(beastDexID uint) (*domain.BeastDex, error)
}

type BeastRepositoryImpl struct {
	DB *gorm.DB
}

func NewBeastRepository(db *gorm.DB) BeastRepository {
	return &BeastRepositoryImpl{DB: db}
}
