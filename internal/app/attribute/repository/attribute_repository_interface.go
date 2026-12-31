package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type AttributeRepository interface {
	CreateAttribute(attribute *domain.Attribute) error
	UpdateAttribute(attribute *domain.Attribute) error
	DeleteAttribute(attributeID uint) error
	GetAttributeByID(attributeID uint) (*domain.Attribute, error)
	GetAttributeByName(name string) (*domain.Attribute, error)
	GetAllAttribute() ([]domain.Attribute, error)
	CheckAttributeNameAvailable(name string) (bool, error)
}

type AttributeRepositoryImpl struct {
	DB *gorm.DB
}

func NewAttributeRepository(db *gorm.DB) AttributeRepository {
	return &AttributeRepositoryImpl{
		DB: db,
	}
}
