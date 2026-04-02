package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) CreateAttribute(attribute *domain.Attribute) error {
	return r.DB.Create(attribute).Error
}
