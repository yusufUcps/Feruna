package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *AttributeServiceImpl) GetAllAttribute() ([]domain.Attribute, error) {
	return s.AttributeRepository.GetAllAttribute()
}
