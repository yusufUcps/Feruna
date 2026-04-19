package service

import (
	"context"
	"strings"

	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/repository"
	effectRepository "github.com/yusufUcps/Feruna/internal/app/efect/repository"
	skillDexRepository "github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
)

type BeastDexService interface {
	CreateBeastDex(request *web.CreateBeastDexRequest) (*domain.BeastDex, error)
	GetBeastDexByID(beastDexID uint) (*domain.BeastDex, error)
	GetAllBeastDex() ([]domain.BeastDex, error)
	GenerateBeastAndCreate(ctx context.Context, request *web.GenerateBeastRequest) (*web.GenerateBeastResponse, error)
}

type BeastDexServiceImpl struct {
	BeastDexRepository  repository.BeastDexRepository
	AttributeRepository attributeRepository.AttributeRepository
	SkillDexRepository  skillDexRepository.SkillDexRepository
	EffectRepository    effectRepository.EffectRepository
	OpenAI              openai.OpenAi
}

func NewBeastDexService(
	beastDexRepository repository.BeastDexRepository,
	attributeRepository attributeRepository.AttributeRepository,
	skillDexRepository skillDexRepository.SkillDexRepository,
	effectRepository effectRepository.EffectRepository,
	openAI openai.OpenAi,
) BeastDexService {
	return &BeastDexServiceImpl{
		BeastDexRepository:  beastDexRepository,
		AttributeRepository: attributeRepository,
		SkillDexRepository:  skillDexRepository,
		EffectRepository:    effectRepository,
		OpenAI:              openAI,
	}
}

func normalizeAttributeKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
