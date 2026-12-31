package openai

import (
	"context"

	"github.com/yusufUcps/Feruna/configs"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type OpenAi interface {
	GenerateBeast(ctx context.Context, request web.GenerateBeastRequest) (*web.GenerateBeastResponse, error)
	GenerateEvolveRecipe(ctx context.Context, request web.GenerateEvolveRecipeOpenAIRequest) (*web.GenerateBeastResponse, error)
	GenerateItem(ctx context.Context, request web.GenerateItemRequest) (*web.GenerateItemResponse, error)
	GenerateItemRecipe(ctx context.Context, request web.GenerateItemRecipeOpenAIRequest) (*web.GenerateItemResponse, error)
	GenerateTechnique(ctx context.Context, request web.GenerateTechniqueRequest) (*web.GenerateTechniqueResponse, error)
}

type OpenAiImpl struct {
	OpenAIConfig *configs.OpenAI
}

func NewOpenAi(openAIConfig *configs.OpenAI) OpenAi {
	return &OpenAiImpl{
		OpenAIConfig: openAIConfig,
	}
}
