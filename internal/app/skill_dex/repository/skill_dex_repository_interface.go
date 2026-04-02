package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type SkillDexRepository interface {
	CreateSkillDex(skillDex *domain.SkillDex, attributeIDs []uint) error
	UpdateSkillDex(skillDex *domain.SkillDex, attributeIDs *[]uint) error
	DeleteSkillDex(skillDexID uint) error
	GetSkillDexByID(skillDexID uint) (*domain.SkillDex, error)
	GetAllSkillDex() ([]domain.SkillDex, error)
}

type SkillDexRepositoryImpl struct {
	DB *gorm.DB
}

func NewSkillDexRepository(db *gorm.DB) SkillDexRepository {
	return &SkillDexRepositoryImpl{
		DB: db,
	}
}
