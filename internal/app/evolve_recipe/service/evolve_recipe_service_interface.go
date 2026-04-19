package service

import (
	"context"

	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	beastRepository "github.com/yusufUcps/Feruna/internal/app/beast/repository"
	evolveRecipeRepository "github.com/yusufUcps/Feruna/internal/app/evolve_recipe/repository"
	skillRepository "github.com/yusufUcps/Feruna/internal/app/skill/repository"
	storageRepository "github.com/yusufUcps/Feruna/internal/app/storage/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
)

type EvolveRecipeService interface {
	GenerateEvolveRecipe(ctx context.Context, accountID uint, request *web.GenerateEvolveRecipeRequest) (*web.GenerateEvolveRecipeResponse, error)
	GetEvolveRecipeByID(evolveRecipeID uint) (*domain.EvolveRecipe, error)
}

type EvolveRecipeServiceImpl struct {
	EvolveRecipeRepository evolveRecipeRepository.EvolveRecipeRepository
	BeastRepository        beastRepository.BeastRepository
	SkillRepository        skillRepository.SkillRepository
	StorageRepository      storageRepository.StorageRepository
	UserRepository         userRepository.UserRepository
	AttributeRepository    attributeRepository.AttributeRepository
	OpenAI                 openai.OpenAi
}

func NewEvolveRecipeService(
	evolveRecipeRepository evolveRecipeRepository.EvolveRecipeRepository,
	beastRepository beastRepository.BeastRepository,
	skillRepository skillRepository.SkillRepository,
	storageRepository storageRepository.StorageRepository,
	userRepository userRepository.UserRepository,
	attributeRepository attributeRepository.AttributeRepository,
	openAI openai.OpenAi,
) EvolveRecipeService {
	return &EvolveRecipeServiceImpl{
		EvolveRecipeRepository: evolveRecipeRepository,
		BeastRepository:        beastRepository,
		SkillRepository:        skillRepository,
		StorageRepository:      storageRepository,
		UserRepository:         userRepository,
		AttributeRepository:    attributeRepository,
		OpenAI:                 openAI,
	}
}
