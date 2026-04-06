package service

import (
	"github.com/yusufUcps/Feruna/internal/app/technique/repository"
	userrepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type TechniqueService interface {
	CreateTechnique(accountID uint, request *web.CreateTechniqueRequest) (*domain.Technique, error)
	UpdateTechnique(accountID uint, techniqueID uint, request *web.UpdateTechniqueRequest) (*domain.Technique, error)
	UpdateTechniqueExperience(accountID uint, techniqueID uint, request *web.UpdateTechniqueExperienceRequest) (*domain.Technique, error)
	UpdateTechniqueLevel(accountID uint, techniqueID uint, request *web.UpdateTechniqueLevelRequest) (*domain.Technique, error)
	DeleteTechnique(accountID uint, techniqueID uint) error
	GetTechniqueByID(accountID uint, techniqueID uint) (*domain.Technique, error)
	GetMyTechniques(accountID uint) ([]domain.Technique, error)
}

type TechniqueServiceImpl struct {
	TechniqueRepository repository.TechniqueRepository
	UserRepository      userrepository.UserRepository
}

func NewTechniqueService(techniqueRepository repository.TechniqueRepository, userRepository userrepository.UserRepository) TechniqueService {
	return &TechniqueServiceImpl{
		TechniqueRepository: techniqueRepository,
		UserRepository:      userRepository,
	}
}
