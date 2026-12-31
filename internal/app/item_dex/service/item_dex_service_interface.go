package service

import (
	"context"

	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	effectRepository "github.com/yusufUcps/Feruna/internal/app/efect/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	skillDexRepository "github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
)

type ItemDexService interface {
	CreateItemDex(request *web.CreateItemDexRequest) (*domain.ItemDex, error)
	UpdateItemDex(itemDexID uint, request *web.UpdateItemDexRequest) (*domain.ItemDex, error)
	GenerateItemAndCreate(ctx context.Context, request *web.GenerateItemRequest) (*web.GenerateItemResponse, error)
	DeleteItemDex(itemDexID uint) error
	GetItemDexByID(itemDexID uint) (*domain.ItemDex, error)
	GetAllItemDex() ([]domain.ItemDex, error)
}

type ItemDexServiceImpl struct {
	ItemDexRepository   repository.ItemDexRepository
	AttributeRepository attributeRepository.AttributeRepository
	SkillDexRepository  skillDexRepository.SkillDexRepository
	EffectRepository    effectRepository.EffectRepository
	OpenAI              openai.OpenAi
}

func NewItemDexService(
	itemDexRepository repository.ItemDexRepository,
	attributeRepository attributeRepository.AttributeRepository,
	skillDexRepository skillDexRepository.SkillDexRepository,
	effectRepository effectRepository.EffectRepository,
	openAI openai.OpenAi,
) ItemDexService {
	return &ItemDexServiceImpl{
		ItemDexRepository:   itemDexRepository,
		AttributeRepository: attributeRepository,
		SkillDexRepository:  skillDexRepository,
		EffectRepository:    effectRepository,
		OpenAI:              openAI,
	}
}
