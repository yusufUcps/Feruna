package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) GetAllAttribute() ([]domain.Attribute, error) {
	var attributes []domain.Attribute

	if err := r.DB.Find(&attributes).Error; err != nil {
		return nil, err
	}

	return attributes, nil
}
