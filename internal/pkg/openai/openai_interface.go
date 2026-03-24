package openai

import (
	"context"

	"github.com/yusufUcps/Feruna/configs"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type OpenAi interface {
	GenerateBeast(ctx context.Context, request web.GenerateBeastRequest) (*web.GenerateBeastResponse, error)
}

type OpenAiImpl struct {
	OpenAIConfig *configs.OpenAI
}

func NewOpenAi(openAIConfig *configs.OpenAI) OpenAi {
	return &OpenAiImpl{
		OpenAIConfig: openAIConfig,
	}
}
