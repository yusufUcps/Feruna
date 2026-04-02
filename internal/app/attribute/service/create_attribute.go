package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *AttributeServiceImpl) CreateAttribute(request *web.CreateAttributeRequest) (*domain.Attribute, error) {
	isAvailable, err := s.AttributeRepository.CheckAttributeNameAvailable(request.Name)
	if err != nil {
		return nil, err
	}

	if !isAvailable {
		return nil, fmt.Errorf("attribute name already exists")
	}

	attribute := &domain.Attribute{
		Name:        request.Name,
		Description: request.Description,
	}

	if err := s.AttributeRepository.CreateAttribute(attribute); err != nil {
		return nil, err
	}

	return s.AttributeRepository.GetAttributeByID(attribute.ID)
}
