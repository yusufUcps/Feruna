package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/sashabaranov/go-openai"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

const beastGenerationPrompt = `You are a game content designer for a monster collecting RPG.
Generate exactly one beast in valid JSON only.

The JSON must match this shape:
{
  "description": "string",
  "prompt": "string",
  "beast_dex": {
    "image": "string",
    "name": "string",
    "species": "string",
    "rarity": "string",
    "quality": "string",
    "description": "string",
    "base_hp": 0,
    "base_energy": 0,
    "base_power": 0,
    "base_resistance": 0,
    "base_speed": 0,
    "base_defense": 0,
    "attributes": [
      {
        "name": "string",
        "description": "string"
      }
    ],
    "skill_dexes": [
      {
        "name": "string",
        "description": "string",
        "type": "active|passive|ultimate|reaction|support",
        "cost": 0,
        "power": 0,
        "attributes": [
          {
            "name": "string",
            "description": "string"
          }
        ],
        "effects": [
          {
            "name": "string",
            "description": "string",
            "type": "damage|buff|debuff|heal|shield|control|utility",
            "stat": "hp|energy|power|resistance|speed|defense|none",
            "change": 0,
            "prob": 0,
            "time": 0,
            "effect_lines": [
              {
                "condition": "string",
                "line": "string"
              }
            ]
          }
        ]
      }
    ]
  }
}

Rules:
- Output JSON only, no markdown.
- Do not include IDs or foreign keys.
- Keep numbers balanced for an RPG.
- Generate at least 1 and at most 6 skills.
- Each skill must have at least 1 effect.
- Each effect must have exactly 2 effect_lines.
- The 2 effect_lines must use conditions "success" and "failed".
- The "success" line describes what happens when the effect is applied.
- The "failed" line describes what happens when the effect does not apply or misses.
- The beast and skills must be consistent with the user's description.
- "prompt" must be a polished image prompt for generating the beast artwork.
- If the user requests a number of skills, obey it.`

func (o *OpenAiImpl) GenerateBeast(ctx context.Context, request web.GenerateBeastRequest) (*web.GenerateBeastResponse, error) {
	if strings.TrimSpace(request.Description) == "" {
		return nil, errors.New("description is required")
	}

	if strings.TrimSpace(o.OpenAIConfig.ApiKey) == "" {
		return nil, errors.New("OPENAI_API_KEY is not configured")
	}

	if request.SkillCount <= 0 {
		request.SkillCount = 3
	}

	if request.SkillCount > 6 {
		request.SkillCount = 6
	}

	if strings.TrimSpace(request.Language) == "" {
		request.Language = "id"
	}

	client := openai.NewClient(o.OpenAIConfig.ApiKey)
	userPrompt := fmt.Sprintf(
		"Description: %s\nSkill count: %d\nLanguage: %s\nReturn field values in the requested language when natural, but keep enum-like type values in English.",
		request.Description,
		request.SkillCount,
		request.Language,
	)

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: beastGenerationPrompt,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: userPrompt,
			},
		},
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
		Temperature: 0.8,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate beast: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New("openai returned no choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return nil, errors.New("openai returned empty content")
	}

	var result web.GenerateBeastResponse
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to decode beast response: %w", err)
	}

	result.Description = strings.TrimSpace(result.Description)
	result.Prompt = strings.TrimSpace(result.Prompt)
	if result.Description == "" {
		result.Description = request.Description
	}

	// normalizeEffectLines(&result)

	return &result, nil
}

func normalizeEffectLines(result *web.GenerateBeastResponse) {
	for skillIndex := range result.BeastDex.SkillDexes {
		skill := &result.BeastDex.SkillDexes[skillIndex]
		for effectIndex := range skill.Effects {
			effect := &skill.Effects[effectIndex]

			successLine := ""
			failedLine := ""

			for _, line := range effect.EffectLines {
				switch strings.ToLower(strings.TrimSpace(line.Condition)) {
				case "success":
					successLine = strings.TrimSpace(line.Line)
				case "failed", "fail":
					failedLine = strings.TrimSpace(line.Line)
				}
			}

			if successLine == "" {
				successLine = fmt.Sprintf("%s berhasil mengenai target.", effect.Name)
			}

			if failedLine == "" {
				failedLine = fmt.Sprintf("%s gagal memberikan efek pada target.", effect.Name)
			}

			effect.EffectLines = []domain.EffectLine{
				{
					Condition: "success",
					Line:      successLine,
				},
				{
					Condition: "failed",
					Line:      failedLine,
				},
			}
		}
	}
}
