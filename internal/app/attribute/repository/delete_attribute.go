package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) DeleteAttribute(attributeID uint) error {
	return r.DB.Delete(&domain.Attribute{}, attributeID).Error
}
