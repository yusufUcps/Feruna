package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *ItemDexRepositoryImpl) GetItemDexByID(itemDexID uint) (*domain.ItemDex, error) {
	var itemDex domain.ItemDex

	if err := r.DB.Preload("Attributes").Preload("Effects").First(&itemDex, itemDexID).Error; err != nil {
		return nil, err
	}

	return &itemDex, nil
}
