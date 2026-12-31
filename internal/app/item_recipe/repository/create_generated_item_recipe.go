package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *ItemRecipeRepositoryImpl) CreateGeneratedItemRecipe(params *CreateGeneratedItemRecipeParams) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(params.ItemDex).Error; err != nil {
			return err
		}

		if len(params.Effects) > 0 {
			for i := range params.Effects {
				params.Effects[i].ItemDexID = params.ItemDex.ID
			}
			if err := tx.Create(&params.Effects).Error; err != nil {
				return err
			}
		}

		if len(params.AttributeIDs) > 0 {
			var attributes []domain.Attribute
			if err := tx.Where("id IN ?", params.AttributeIDs).Find(&attributes).Error; err != nil {
				return err
			}
			if err := tx.Model(params.ItemDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		params.Recipe.ItemDexID = params.ItemDex.ID
		if err := tx.Create(params.Recipe).Error; err != nil {
			return err
		}

		if len(params.Ingredients) > 0 {
			for i := range params.Ingredients {
				params.Ingredients[i].RecipeID = params.Recipe.ID
			}
			if err := tx.Create(&params.Ingredients).Error; err != nil {
				return err
			}
		}

		for _, storage := range params.ConsumedStorages {
			if err := tx.Model(&domain.Storage{}).Where("id = ?", storage.ID).Updates(map[string]interface{}{
				"user_id":     storage.UserID,
				"item_dex_id": storage.ItemDexID,
				"quantity":    storage.Quantity,
			}).Error; err != nil {
				return err
			}
		}

		for _, history := range params.ConsumedHistories {
			historyCopy := history
			if err := tx.Create(&historyCopy).Error; err != nil {
				return err
			}
		}

		if params.ProducedStorage != nil {
			params.ProducedStorage.ItemDexID = params.ItemDex.ID
			if params.ProducedStorage.ID == 0 {
				if err := tx.Create(params.ProducedStorage).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Model(&domain.Storage{}).Where("id = ?", params.ProducedStorage.ID).Updates(map[string]interface{}{
					"user_id":     params.ProducedStorage.UserID,
					"item_dex_id": params.ProducedStorage.ItemDexID,
					"quantity":    params.ProducedStorage.Quantity,
				}).Error; err != nil {
					return err
				}
			}
		}

		if params.ProducedHistory != nil {
			params.ProducedHistory.StorageID = params.ProducedStorage.ID
			if err := tx.Create(params.ProducedHistory).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
