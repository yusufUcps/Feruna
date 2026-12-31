package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *StorageRepositoryImpl) GetStorageByUserAndItem(userID uint, itemDexID uint) (*domain.Storage, error) {
	var storage domain.Storage

	if err := r.DB.Preload("ItemDex").
		Preload("ItemDex.Attributes").
		Preload("ItemDex.Effects").
		Preload("ItemDex.Effects.SkillDex").
		Preload("ItemDex.Effects.SkillDex.Attributes").
		Preload("ItemDex.Effects.SkillDex.Effects").
		Where("user_id = ? AND item_dex_id = ?", userID, itemDexID).
		First(&storage).Error; err != nil {
		return nil, err
	}

	return &storage, nil
}
