package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

func (r *SkillDexRepositoryImpl) UpdateSkillDex(skillDex *domain.SkillDex, attributeIDs *[]uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.SkillDex{}).
			Where("id = ?", skillDex.ID).
			Updates(skillDex).Error; err != nil {
			return err
		}

		if attributeIDs != nil {
			attributes, err := loadAttributesByIDs(tx, *attributeIDs)
			if err != nil {
				return err
			}

			if err := tx.Model(skillDex).Association("Attributes").Replace(attributes); err != nil {
				return err
			}
		}

		return nil
	})
}
