package repository

import "gorm.io/gorm"

func preloadItemRecipe(db *gorm.DB) *gorm.DB {
	return db.
		Preload("ItemDex").
		Preload("ItemDex.Attributes").
		Preload("ItemDex.Effects").
		Preload("ItemDex.Effects.SkillDex").
		Preload("ItemDex.Effects.SkillDex.Attributes").
		Preload("ItemDex.Effects.SkillDex.Effects").
		Preload("Technique").
		Preload("Technique.TechniqueDex").
		Preload("Technique.TechniqueDex.Attributes").
		Preload("Creator").
		Preload("Ingredients").
		Preload("Ingredients.ItemDex").
		Preload("Ingredients.ItemDex.Attributes").
		Preload("Ingredients.ItemDex.Effects").
		Preload("Ingredients.ItemDex.Effects.SkillDex").
		Preload("Ingredients.ItemDex.Effects.SkillDex.Attributes").
		Preload("Ingredients.ItemDex.Effects.SkillDex.Effects")
}
