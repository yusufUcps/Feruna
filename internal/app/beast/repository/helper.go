package repository

import "gorm.io/gorm"

func preloadBeast(db *gorm.DB) *gorm.DB {
	return db.
		Preload("BeastDex").
		Preload("BeastDex.Attributes").
		Preload("BeastDex.WeaknessAttributes").
		Preload("Skills").
		Preload("Skills.SkillDex").
		Preload("Skills.SkillDex.Attributes").
		Preload("Skills.SkillDex.Effects")
}
