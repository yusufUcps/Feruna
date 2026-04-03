package service

import (
	"context"

	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
)

type TechniqueDexService interface {
	CreateTechniqueDex(request *web.CreateTechniqueDexRequest) (*domain.TechniqueDex, error)
	UpdateTechniqueDex(techniqueDexID uint, request *web.UpdateTechniqueDexRequest) (*domain.TechniqueDex, error)
	GenerateTechniqueAndCreate(ctx context.Context, request *web.GenerateTechniqueRequest) (*web.GenerateTechniqueResponse, error)
	DeleteTechniqueDex(techniqueDexID uint) error
	GetTechniqueDexByID(techniqueDexID uint) (*domain.TechniqueDex, error)
	GetAllTechniqueDex() ([]domain.TechniqueDex, error)
}

type TechniqueDexServiceImpl struct {
	TechniqueDexRepository repository.TechniqueDexRepository
	AttributeRepository    attributeRepository.AttributeRepository
	OpenAI                 openai.OpenAi
}

func NewTechniqueDexService(
	techniqueDexRepository repository.TechniqueDexRepository,
	attributeRepository attributeRepository.AttributeRepository,
	openAI openai.OpenAi,
) TechniqueDexService {
	return &TechniqueDexServiceImpl{
		TechniqueDexRepository: techniqueDexRepository,
		AttributeRepository:    attributeRepository,
		OpenAI:                 openAI,
	}
}
