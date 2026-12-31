package repository

import "gorm.io/gorm"

func preloadTechnique(db *gorm.DB) *gorm.DB {
	return db.Preload("TechniqueDex").Preload("TechniqueDex.Attributes")
}
