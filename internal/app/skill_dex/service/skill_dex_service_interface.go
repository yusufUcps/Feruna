package service

import (
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type SkillDexService interface {
	CreateSkillDex(request *web.CreateSkillDexRequest) (*domain.SkillDex, error)
	UpdateSkillDex(skillDexID uint, request *web.UpdateSkillDexRequest) (*domain.SkillDex, error)
	DeleteSkillDex(skillDexID uint) error
	GetSkillDexByID(skillDexID uint) (*domain.SkillDex, error)
	GetAllSkillDex() ([]domain.SkillDex, error)
}

type SkillDexServiceImpl struct {
	SkillDexRepository repository.SkillDexRepository
}

func NewSkillDexService(skillDexRepository repository.SkillDexRepository) SkillDexService {
	return &SkillDexServiceImpl{
		SkillDexRepository: skillDexRepository,
	}
}
