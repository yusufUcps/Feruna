package service

import (
	"github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type AttributeService interface {
	CreateAttribute(request *web.CreateAttributeRequest) (*domain.Attribute, error)
	UpdateAttribute(attributeID uint, request *web.UpdateAttributeRequest) (*domain.Attribute, error)
	DeleteAttribute(attributeID uint) error
	GetAttributeByID(attributeID uint) (*domain.Attribute, error)
	GetAllAttribute() ([]domain.Attribute, error)
}

type AttributeServiceImpl struct {
	AttributeRepository repository.AttributeRepository
}

func NewAttributeService(attributeRepository repository.AttributeRepository) AttributeService {
	return &AttributeServiceImpl{
		AttributeRepository: attributeRepository,
	}
}
