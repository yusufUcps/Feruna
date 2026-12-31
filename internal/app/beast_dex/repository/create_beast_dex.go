package repository

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *BeastDexRepositoryImpl) CreateBeastDex(beastDex *domain.BeastDex, attributeIDs []uint, weaknessAttributeIDs []uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(beastDex).Error; err != nil {
			return err
		}

		attributes, err := loadBeastDexAttributes(tx, attributeIDs)
		if err != nil {
			return err
		}

		if len(attributes) > 0 {
			if err := tx.Model(beastDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		weaknessAttributes, err := loadBeastDexAttributes(tx, weaknessAttributeIDs)
		if err != nil {
			return err
		}

		if len(weaknessAttributes) > 0 {
			if err := tx.Model(beastDex).Association("WeaknessAttributes").Replace(weaknessAttributes); err != nil {
				return err
			}
		}

		return nil
	})
}

func loadBeastDexAttributes(tx *gorm.DB, attributeIDs []uint) ([]domain.Attribute, error) {
	if len(attributeIDs) == 0 {
		return nil, nil
	}

	uniqueIDs := make([]uint, 0, len(attributeIDs))
	seen := make(map[uint]struct{}, len(attributeIDs))
	for _, id := range attributeIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	var attributes []domain.Attribute
	if err := tx.Where("id IN ?", uniqueIDs).Find(&attributes).Error; err != nil {
		return nil, err
	}

	if len(attributes) != len(uniqueIDs) {
		return nil, fmt.Errorf("one or more attributes not found")
	}

	return attributes, nil
}
