package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *EvolveRecipeRepositoryImpl) CreateGeneratedEvolveRecipe(params *CreateGeneratedEvolveRecipeParams) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(params.ToDex).Error; err != nil {
			return err
		}

		attributes, err := loadAttributesByIDs(tx, params.AttributeIDs)
		if err != nil {
			return err
		}
		if len(attributes) > 0 {
			if err := tx.Model(params.ToDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		weaknessAttributes, err := loadAttributesByIDs(tx, params.WeaknessAttributeIDs)
		if err != nil {
			return err
		}
		if len(weaknessAttributes) > 0 {
			if err := tx.Model(params.ToDex).Association("WeaknessAttributes").Replace(weaknessAttributes); err != nil {
				return err
			}
		}

		for index := range params.SkillSpecs {
			spec := &params.SkillSpecs[index]
			spec.SkillDex.BeastDexID = &params.ToDex.ID

			if err := tx.Create(&spec.SkillDex).Error; err != nil {
				return err
			}

			if len(spec.AttributeIDs) > 0 {
				skillAttributes, err := loadAttributesByIDs(tx, spec.AttributeIDs)
				if err != nil {
					return err
				}
				if err := tx.Model(&spec.SkillDex).Association("Attributes").Replace(skillAttributes); err != nil {
					return err
				}
			}

			for effectIndex := range spec.Effects {
				spec.Effects[effectIndex].SkillDexID = spec.SkillDex.ID
				if err := tx.Create(&spec.Effects[effectIndex]).Error; err != nil {
					return err
				}

				lines := spec.EffectLines[effectIndex]
				for lineIndex := range lines {
					lines[lineIndex].EffectID = spec.Effects[effectIndex].ID
				}
				if len(lines) > 0 {
					if err := tx.Create(&lines).Error; err != nil {
						return err
					}
				}
			}
		}

		params.Recipe.ToDexID = params.ToDex.ID
		if err := tx.Create(params.Recipe).Error; err != nil {
			return err
		}

		for index := range params.Items {
			params.Items[index].EvolveID = params.Recipe.ID
		}
		if len(params.Items) > 0 {
			if err := tx.Create(&params.Items).Error; err != nil {
				return err
			}
		}

		params.BeastUpdate.BeastDexID = params.ToDex.ID
		if err := tx.Model(&domain.Beast{}).Where("id = ?", params.BeastUpdate.ID).Updates(map[string]interface{}{
			"user_id":      params.BeastUpdate.UserID,
			"beast_dex_id": params.BeastUpdate.BeastDexID,
			"name":         params.BeastUpdate.Name,
			"image":        params.BeastUpdate.Image,
			"species":      params.BeastUpdate.Species,
			"rarity":       params.BeastUpdate.Rarity,
			"quality":      params.BeastUpdate.Quality,
			"description":  params.BeastUpdate.Description,
			"level":        params.BeastUpdate.Level,
			"experience":   params.BeastUpdate.Experience,
			"hp":           params.BeastUpdate.HP,
			"energy":       params.BeastUpdate.Energy,
			"power":        params.BeastUpdate.Power,
			"resistance":   params.BeastUpdate.Resistance,
			"speed":        params.BeastUpdate.Speed,
			"defense":      params.BeastUpdate.Defense,
		}).Error; err != nil {
			return err
		}

		if err := tx.Where("beast_id = ?", params.BeastUpdate.ID).Delete(&domain.Skill{}).Error; err != nil {
			return err
		}

		for index := range params.OwnedSkills {
			params.OwnedSkills[index].BeastID = params.BeastUpdate.ID
			params.OwnedSkills[index].SkillDexID = params.SkillSpecs[index].SkillDex.ID
		}
		if len(params.OwnedSkills) > 0 {
			if err := tx.Create(&params.OwnedSkills).Error; err != nil {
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

		return nil
	})
}
