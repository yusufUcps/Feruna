package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *AttributeServiceImpl) GetAttributeByID(attributeID uint) (*domain.Attribute, error) {
	return s.AttributeRepository.GetAttributeByID(attributeID)
}
