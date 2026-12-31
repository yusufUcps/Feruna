package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) GetAttributeByID(attributeID uint) (*domain.Attribute, error) {
	var attribute domain.Attribute

	if err := r.DB.First(&attribute, attributeID).Error; err != nil {
		return nil, err
	}

	return &attribute, nil
}
