package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type TechniqueDexRepository interface {
	CreateTechniqueDex(techniqueDex *domain.TechniqueDex, attributeIDs []uint) error
	UpdateTechniqueDex(techniqueDex *domain.TechniqueDex, attributeIDs *[]uint) error
	DeleteTechniqueDex(techniqueDexID uint) error
	GetTechniqueDexByID(techniqueDexID uint) (*domain.TechniqueDex, error)
	GetAllTechniqueDex() ([]domain.TechniqueDex, error)
}

type TechniqueDexRepositoryImpl struct {
	DB *gorm.DB
}

func NewTechniqueDexRepository(db *gorm.DB) TechniqueDexRepository {
	return &TechniqueDexRepositoryImpl{
		DB: db,
	}
}
