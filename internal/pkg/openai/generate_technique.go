package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/sashabaranov/go-openai"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

var allowedTechniqueRanks = []string{
	"common",
	"uncommon",
	"rare",
	"epic",
	"elite",
	"master",
	"grandmaster",
	"legendary",
	"mythic",
	"divine",
}

var allowedTechniqueTypes = []string{
	"item_process",
	"evolution",
}

const techniqueGenerationPrompt = `You are a game content designer for a monster collecting RPG.
Generate exactly one technique in valid JSON only.

The JSON must match this shape:
{
  "description": "string",
  "prompt": "string",
  "technique_dex": {
    "name": "string",
    "description": "string",
    "rank": "string",
    "type": "item_process|evolution",
    "item_types": ["string"],
    "attributes": [
      {
        "name": "string",
        "description": "string"
      }
    ]
  }
}

Rules:
- Output JSON only, no markdown.
- Do not include IDs or foreign keys.
- The technique is only intended for processing items or assisting beast evolution.
- "rank" must be exactly one of these 10 values: common, uncommon, rare, epic, elite, master, grandmaster, legendary, mythic, divine.
- "type" must be exactly one of these 2 values: item_process, evolution.
- "item_types" must contain 1 or more values and each value must be exactly one of: inti, esensi, relik, logam, batu, kristal, tulang, sisik, tumbuhan, darah, organ.
- "attributes" may contain one or more attributes and must fit the technique concept.
- "technique_dex.description" must be highly detailed and explicit.
- The description must explain step by step how the technique process works.
- The description must explain what is created, changed, fused, refined, awakened, stabilized, or evolved by the technique.
- The description must explain the resulting effects, the possible outcomes, and the possible success or failure variations.
- The description must explain the strengths, advantages, limitations, weaknesses, and risks of the technique.
- If the technique is for item processing, explain how multiple items are combined into one item.
- If the technique is for evolution, explain how the technique helps the beast evolution process and what role the items play.
- The technique concept, rank, type, item_types, and attributes must be internally consistent.
- "prompt" must be a polished visual concept prompt for artwork that represents the ritual, forge, laboratory, altar, or process scene of the technique.
`

func (o *OpenAiImpl) GenerateTechnique(ctx context.Context, request web.GenerateTechniqueRequest) (*web.GenerateTechniqueResponse, error) {
	if strings.TrimSpace(request.Description) == "" {
		return nil, errors.New("description is required")
	}

	if strings.TrimSpace(o.OpenAIConfig.ApiKey) == "" {
		return nil, errors.New("OPENAI_API_KEY is not configured")
	}

	if strings.TrimSpace(request.Language) == "" {
		request.Language = "id"
	}

	client := openai.NewClient(o.OpenAIConfig.ApiKey)
	userPrompt := fmt.Sprintf(
		"Description: %s\nLanguage: %s\nReturn field values in the requested language when natural, but keep enum-like values in English.",
		request.Description,
		request.Language,
	)

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: techniqueGenerationPrompt,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: userPrompt,
			},
		},
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
		Temperature: 0.85,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate technique: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New("openai returned no choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return nil, errors.New("openai returned empty content")
	}

	var result web.GenerateTechniqueResponse
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to decode technique response: %w", err)
	}

	result.Description = strings.TrimSpace(result.Description)
	result.Prompt = strings.TrimSpace(result.Prompt)
	if result.Description == "" {
		result.Description = request.Description
	}
	result.TechniqueDex.Description = result.Description

	result.TechniqueDex.Rank = normalizeEnumValue(result.TechniqueDex.Rank, allowedTechniqueRanks, "common")
	result.TechniqueDex.Type = normalizeEnumValue(result.TechniqueDex.Type, allowedTechniqueTypes, "item_process")
	result.TechniqueDex.ItemTypes = normalizeTechniqueItemTypes(result.TechniqueDex.ItemTypes)
	result.TechniqueDex.Attributes = uniqueAttributes(result.TechniqueDex.Attributes)
	if len(result.TechniqueDex.ItemTypes) == 0 {
		result.TechniqueDex.ItemTypes = []string{"inti"}
	}

	return &result, nil
}

func normalizeTechniqueItemTypes(itemTypes []string) []string {
	normalized := make([]string, 0, len(itemTypes))
	seen := make(map[string]struct{}, len(itemTypes))

	for _, itemType := range itemTypes {
		value := normalizeEnumValue(itemType, allowedItemTypes, "")
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	return normalized
}
