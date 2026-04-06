package service

import (
	"github.com/yusufUcps/Feruna/internal/app/beast/repository"
	skillrepository "github.com/yusufUcps/Feruna/internal/app/skill/repository"
	userrepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type BeastService interface {
	CreateBeast(accountID uint, request *web.CreateBeastRequest) (*domain.Beast, error)
	UpdateBeast(accountID uint, beastID uint, request *web.UpdateBeastRequest) (*domain.Beast, error)
	UpdateBeastExperience(accountID uint, beastID uint, request *web.UpdateBeastExperienceRequest) (*domain.Beast, error)
	UpdateBeastLevel(accountID uint, beastID uint, request *web.UpdateBeastLevelRequest) (*domain.Beast, error)
	UpdateSkill(accountID uint, beastID uint, skillID uint, request *web.UpdateOwnedSkillRequest) (*domain.Beast, error)
	UpdateSkillExperience(accountID uint, beastID uint, skillID uint, request *web.UpdateSkillExperienceRequest) (*domain.Beast, error)
	UpdateSkillLevel(accountID uint, beastID uint, skillID uint, request *web.UpdateSkillLevelRequest) (*domain.Beast, error)
	DeleteBeast(accountID uint, beastID uint) error
	GetBeastByID(accountID uint, beastID uint) (*domain.Beast, error)
	GetMyBeasts(accountID uint) ([]domain.Beast, error)
}

type BeastServiceImpl struct {
	BeastRepository repository.BeastRepository
	SkillRepository skillrepository.SkillRepository
	UserRepository  userrepository.UserRepository
}

func NewBeastService(beastRepository repository.BeastRepository, skillRepository skillrepository.SkillRepository, userRepository userrepository.UserRepository) BeastService {
	return &BeastServiceImpl{
		BeastRepository: beastRepository,
		SkillRepository: skillRepository,
		UserRepository:  userRepository,
	}
}
