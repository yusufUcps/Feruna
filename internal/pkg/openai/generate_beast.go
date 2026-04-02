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

var allowedRarityOrder = []string{
	"common",
	"uncommon",
	"rare",
	"epic",
	"legendary",
	"mythic",
	"ancient",
	"divine",
	"transcendent",
	"primordial",
}

var allowedQualityOrder = []string{
	"baby",
	"juvenile",
	"adolescent",
	"adult",
	"elite",
	"veteran",
	"champion",
	"apex",
	"ascendant",
	"eternal",
}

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
- "rarity" must be exactly one of these 10 levels (ascending): common, uncommon, rare, epic, legendary, mythic, ancient, divine, transcendent, primordial.
- "quality" must be exactly one of these 10 levels (ascending), starting from baby: baby, juvenile, adolescent, adult, elite, veteran, champion, apex, ascendant, eternal.
- Generate at least 1 and at most 6 skills.
- "beast_dex.description" must be long and highly detailed. A long paragraph is preferred.
- "beast_dex.description" must describe the beast's physical form in words (body shape, limbs, skin/fur/scales, face, aura, colors, size, posture, movement style, and distinctive visual traits).
- The description should be vivid and complete so a reader can clearly imagine the beast without seeing an image.
- Prioritize rich descriptive wording over brevity.
- Skills may have attributes and may have effects.
- If a skill has attributes but no effects, that is valid.
- If a skill has effects but no attributes, that is valid.
- If a skill has neither attributes nor effects, it must be a direct power skill and "power" must be > 0.
- If a skill has effects, each effect should include exactly 2 effect_lines.
- The 2 effect_lines must use conditions "success" and "failed".
- The "success" line describes what happens when the effect is applied.
- The "failed" line describes what happens when the effect does not apply or misses.
- For each effect:
  - "change" is the percentage change on the selected "stat" and can be positive (buff) or negative (debuff).
  - "prob" is the success percentage from 0 to 100.
  - "time" is the number of turns the effect lasts when it succeeds.
  - Example: defense buff 10% for 3 turns with guaranteed success => stat="defense", change=10, prob=100, time=3.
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
		"Description: %s\nSkill count: %d\nLanguage: %s\nGenerate a very detailed and long beast_dex.description with rich visual wording.\nReturn field values in the requested language when natural, but keep enum-like type values in English.",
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

	normalizeRarityAndQuality(&result)
	normalizeEffectLines(&result)
	normalizeSkillRules(&result)

	return &result, nil
}

func normalizeRarityAndQuality(result *web.GenerateBeastResponse) {
	result.BeastDex.Rarity = normalizeEnumValue(result.BeastDex.Rarity, allowedRarityOrder, "common")
	result.BeastDex.Quality = normalizeEnumValue(result.BeastDex.Quality, allowedQualityOrder, "baby")
}

func normalizeEnumValue(value string, allowed []string, fallback string) string {
	cleaned := strings.ToLower(strings.TrimSpace(value))
	for _, item := range allowed {
		if cleaned == item {
			return item
		}
	}
	return fallback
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

func normalizeSkillRules(result *web.GenerateBeastResponse) {
	for skillIndex := range result.BeastDex.SkillDexes {
		skill := &result.BeastDex.SkillDexes[skillIndex]

		if len(skill.Attributes) == 0 && len(skill.Effects) == 0 && skill.Power <= 0 {
			skill.Power = 10
		}

		for effectIndex := range skill.Effects {
			effect := &skill.Effects[effectIndex]
			if effect.Prob < 0 {
				effect.Prob = 0
			}
			if effect.Prob > 100 {
				effect.Prob = 100
			}
			if effect.Time < 0 {
				effect.Time = 0
			}
		}
	}
}
