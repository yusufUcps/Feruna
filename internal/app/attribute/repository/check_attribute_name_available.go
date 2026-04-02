package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *AttributeRepositoryImpl) CheckAttributeNameAvailable(name string) (bool, error) {
	var attribute domain.Attribute

	if err := r.DB.Where("name = ?", name).First(&attribute).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return true, nil
		}
		return false, err
	}

	return false, nil
}
