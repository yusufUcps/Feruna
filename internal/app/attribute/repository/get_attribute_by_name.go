package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) GetAttributeByName(name string) (*domain.Attribute, error) {
	var attribute domain.Attribute

	if err := r.DB.Where("name = ?", name).First(&attribute).Error; err != nil {
		return nil, err
	}

	return &attribute, nil
}
