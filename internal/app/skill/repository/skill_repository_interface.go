package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type SkillRepository interface {
	UpdateSkill(skill *domain.Skill) error
	UpdateSkillExperience(skillID uint, experience int, level int) error
	UpdateSkillLevel(skillID uint, level int) error
	GetSkillByIDAndBeastID(skillID uint, beastID uint) (*domain.Skill, error)
	GetSkillDexByID(skillDexID uint) (*domain.SkillDex, error)
	GetSkillDexesByBeastDexID(beastDexID uint) ([]domain.SkillDex, error)
}

type SkillRepositoryImpl struct {
	DB *gorm.DB
}

func NewSkillRepository(db *gorm.DB) SkillRepository {
	return &SkillRepositoryImpl{DB: db}
}
