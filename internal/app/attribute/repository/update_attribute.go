package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AttributeRepositoryImpl) UpdateAttribute(attribute *domain.Attribute) error {
	return r.DB.Model(&domain.Attribute{}).
		Where("id = ?", attribute.ID).
		Updates(attribute).Error
}
