package repository

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func loadAttributesByIDs(tx *gorm.DB, attributeIDs []uint) ([]domain.Attribute, error) {
	if len(attributeIDs) == 0 {
		return []domain.Attribute{}, nil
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
