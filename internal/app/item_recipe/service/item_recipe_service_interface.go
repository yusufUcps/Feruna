package service

import (
	"context"

	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	itemDexRepository "github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/repository"
	storageRepository "github.com/yusufUcps/Feruna/internal/app/storage/repository"
	techniqueRepository "github.com/yusufUcps/Feruna/internal/app/technique/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
)

type ItemRecipeService interface {
	GenerateItemRecipe(ctx context.Context, accountID uint, request *web.GenerateItemRecipeRequest) (*web.GenerateItemRecipeResponse, error)
	GetItemRecipeByID(itemRecipeID uint) (*domain.ItemRecipe, error)
}

type ItemRecipeServiceImpl struct {
	ItemRecipeRepository repository.ItemRecipeRepository
	ItemDexRepository    itemDexRepository.ItemDexRepository
	StorageRepository    storageRepository.StorageRepository
	TechniqueRepository  techniqueRepository.TechniqueRepository
	UserRepository       userRepository.UserRepository
	AttributeRepository  attributeRepository.AttributeRepository
	OpenAI               openai.OpenAi
}

func NewItemRecipeService(
	itemRecipeRepository repository.ItemRecipeRepository,
	itemDexRepository itemDexRepository.ItemDexRepository,
	storageRepository storageRepository.StorageRepository,
	techniqueRepository techniqueRepository.TechniqueRepository,
	userRepository userRepository.UserRepository,
	attributeRepository attributeRepository.AttributeRepository,
	openAI openai.OpenAi,
) ItemRecipeService {
	return &ItemRecipeServiceImpl{
		ItemRecipeRepository: itemRecipeRepository,
		ItemDexRepository:    itemDexRepository,
		StorageRepository:    storageRepository,
		TechniqueRepository:  techniqueRepository,
		UserRepository:       userRepository,
		AttributeRepository:  attributeRepository,
		OpenAI:               openAI,
	}
}
