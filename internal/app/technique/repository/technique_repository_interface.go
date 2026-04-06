package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type TechniqueRepository interface {
	CreateTechnique(technique *domain.Technique) error
	UpdateTechnique(technique *domain.Technique) error
	UpdateTechniqueExperience(techniqueID uint, experience int, level int) error
	UpdateTechniqueLevel(techniqueID uint, level int) error
	DeleteTechnique(techniqueID uint) error
	GetTechniqueByID(techniqueID uint) (*domain.Technique, error)
	GetTechniquesByUserID(userID uint) ([]domain.Technique, error)
	GetTechniqueDexByID(techniqueDexID uint) (*domain.TechniqueDex, error)
}

type TechniqueRepositoryImpl struct {
	DB *gorm.DB
}

func NewTechniqueRepository(db *gorm.DB) TechniqueRepository {
	return &TechniqueRepositoryImpl{DB: db}
}
