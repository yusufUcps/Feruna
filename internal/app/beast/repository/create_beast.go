package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *BeastRepositoryImpl) CreateBeastWithSkills(beast *domain.Beast, skills []domain.Skill) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(beast).Error; err != nil {
			return err
		}

		if len(skills) == 0 {
			return nil
		}

		for i := range skills {
			skills[i].BeastID = beast.ID
		}

		return tx.Create(&skills).Error
	})
}
