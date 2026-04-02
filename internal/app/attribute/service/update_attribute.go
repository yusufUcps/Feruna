package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *AttributeServiceImpl) UpdateAttribute(attributeID uint, request *web.UpdateAttributeRequest) (*domain.Attribute, error) {
	existingAttribute, err := s.AttributeRepository.GetAttributeByID(attributeID)
	if err != nil {
		return nil, err
	}

	if request.Name != nil && *request.Name != existingAttribute.Name {
		isAvailable, err := s.AttributeRepository.CheckAttributeNameAvailable(*request.Name)
		if err != nil {
			return nil, err
		}

		if !isAvailable {
			return nil, fmt.Errorf("attribute name already exists")
		}

		existingAttribute.Name = *request.Name
	}

	if request.Description != nil {
		existingAttribute.Description = *request.Description
	}

	if err := s.AttributeRepository.UpdateAttribute(&domain.Attribute{
		ID:          existingAttribute.ID,
		Name:        existingAttribute.Name,
		Description: existingAttribute.Description,
	}); err != nil {
		return nil, err
	}

	return s.AttributeRepository.GetAttributeByID(attributeID)
}
