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

var allowedItemTypes = []string{
	"inti",
	"esensi",
	"relik",
	"logam",
	"batu",
	"kristal",
	"tulang",
	"sisik",
	"tumbuhan",
	"darah",
	"organ",
}

const itemGenerationPrompt = `You are a game content designer for a monster collecting RPG.
Generate exactly one item in valid JSON only.

The JSON must match this shape:
{
  "description": "string",
  "prompt": "string",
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
  ],
  "item_dex": {
    "image": "string",
    "name": "string",
    "description": "string",
    "type": "inti|esensi|relik|logam|batu|kristal|tulang|sisik|tumbuhan|darah|organ",
    "rarity": "string",
    "attributes": [
      {
        "name": "string",
        "description": "string"
      }
    ],
    "effects": [
      {
        "stat": "hp|energy|power|resistance|speed|defense|none",
        "bonus": 0,
        "skill_name": "string",
        "skill_prob": 0
      }
    ]
  }
}

Rules:
- Output JSON only, no markdown.
- Do not include IDs or foreign keys.
- "rarity" must be exactly one of these 10 levels (ascending): common, uncommon, rare, epic, legendary, mythic, ancient, divine, transcendent, primordial.
- The number of item effects must follow rarity exactly:
  - common = 1 effect
  - uncommon = 2 effects
  - rare = 3 effects
  - epic = 4 effects
  - legendary = 5 effects
  - mythic = 6 effects
  - ancient = 7 effects
  - divine = 8 effects
  - transcendent = 9 effects
  - primordial = 10 effects
- "item_dex.type" must be exactly one of these 11 values: inti, esensi, relik, logam, batu, kristal, tulang, sisik, tumbuhan, darah, organ.
- Generate at least 1 and at most 6 skill_dexes.
- Generated skills must follow the same style and structure as beast skills.
- Skills may have attributes and may have effects.
- If a skill has effects, each effect should include exactly 2 effect_lines.
- The 2 effect_lines must use conditions "success" and "failed".
- If an item effect uses a skill, "skill_name" must exactly match one generated skill_dex name.
- Generate at least 1 and at most 6 item effects.
- An item may have more than one effect.
- Each effect must contain at least one meaningful outcome:
  - stat bonus only, or
  - skill chance only, or
  - both stat bonus and skill chance.
- If an effect does not grant a skill chance, use "skill_name" as empty string and "skill_prob" as 0.
- If an effect does not grant a stat bonus, use "stat" as "none" and "bonus" as 0.
- If an effect grants a skill, "skill_prob" must be a percentage from 1 to 100.
- "item_dex.attributes" may contain more than one attribute.
- "item_dex.description" must be very detailed and clear.
- The description must explain the item's origin, uniqueness, core capabilities, possible outcomes when used, and any special interaction with certain species or attributes.
- The description must explain the item's visual form in detail, including shape, material, texture, color, ornament, wear marks, emitted aura/light, moving parts, and overall silhouette.
- The description should clearly communicate whether the item is consumable, wearable, relic-like, crafted, natural, or ritualistic when relevant.
- The item concept, attributes, rarity, and effects must be internally consistent.
- "prompt" must be a polished image prompt for generating the item artwork.
`

func (o *OpenAiImpl) GenerateItem(ctx context.Context, request web.GenerateItemRequest) (*web.GenerateItemResponse, error) {
	if strings.TrimSpace(request.Description) == "" {
		return nil, errors.New("description is required")
	}

	if strings.TrimSpace(o.OpenAIConfig.ApiKey) == "" {
		return nil, errors.New("OPENAI_API_KEY is not configured")
	}

	if request.EffectCount <= 0 {
		request.EffectCount = 3
	}
	if request.EffectCount > 6 {
		request.EffectCount = 6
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
		"Description: %s\nEffect count: %d\nSkill count: %d\nLanguage: %s\nReturn field values in the requested language when natural, but keep enum-like values in English.",
		request.Description,
		request.EffectCount,
		request.SkillCount,
		request.Language,
	)

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: itemGenerationPrompt,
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
		return nil, fmt.Errorf("failed to generate item: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New("openai returned no choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return nil, errors.New("openai returned empty content")
	}

	var result web.GenerateItemResponse
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to decode item response: %w", err)
	}

	result.Description = strings.TrimSpace(result.Description)
	result.Prompt = strings.TrimSpace(result.Prompt)
	if result.Description == "" {
		result.Description = request.Description
	}
	result.ItemDex.Description = result.Description

	result.ItemDex.Rarity = normalizeEnumValue(result.ItemDex.Rarity, allowedRarityOrder, "common")
	result.ItemDex.Type = normalizeEnumValue(result.ItemDex.Type, allowedItemTypes, "inti")
	result.ItemDex.Attributes = uniqueAttributes(result.ItemDex.Attributes)
	result.SkillDexes = normalizeGeneratedItemSkillDexes(result.SkillDexes)
	result.ItemDex.Effects = normalizeGeneratedItemEffects(result.ItemDex.Effects, result.SkillDexes, result.ItemDex.Rarity)

	return &result, nil
}

func normalizeGeneratedItemSkillDexes(skillDexes []domain.SkillDex) []domain.SkillDex {
	for i := range skillDexes {
		skillDex := &skillDexes[i]
		skillDex.Attributes = uniqueAttributes(skillDex.Attributes)

		if len(skillDex.Attributes) == 0 && len(skillDex.Effects) == 0 && skillDex.Power <= 0 {
			skillDex.Power = 10
		}

		response := web.GenerateBeastResponse{
			BeastDex: domain.BeastDex{
				SkillDexes: []domain.SkillDex{*skillDex},
			},
		}
		normalizeEffectLines(&response)
		normalizedSkill := response.BeastDex.SkillDexes[0]
		normalizedSkill.Attributes = skillDex.Attributes

		for effectIndex := range normalizedSkill.Effects {
			effect := &normalizedSkill.Effects[effectIndex]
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

		skillDexes[i] = normalizedSkill
	}

	return skillDexes
}

func normalizeGeneratedItemEffects(effects []web.GeneratedItemEffect, skillDexes []domain.SkillDex, rarity string) []web.GeneratedItemEffect {
	if len(effects) == 0 {
		effects = []web.GeneratedItemEffect{
			{Stat: "power", Bonus: 5, SkillName: "", SkillProb: 0},
		}
	}

	skillNames := make(map[string]string, len(skillDexes))
	for _, skill := range skillDexes {
		key := strings.ToLower(strings.TrimSpace(skill.Name))
		if key == "" {
			continue
		}
		skillNames[key] = strings.TrimSpace(skill.Name)
	}

	normalized := make([]web.GeneratedItemEffect, 0, len(effects))
	for _, effect := range effects {
		effect.Stat = strings.ToLower(strings.TrimSpace(effect.Stat))
		switch effect.Stat {
		case "hp", "energy", "power", "resistance", "speed", "defense", "none":
		default:
			effect.Stat = "none"
		}

		if effect.SkillProb < 0 {
			effect.SkillProb = 0
		}
		if effect.SkillProb > 100 {
			effect.SkillProb = 100
		}

		skillNameKey := strings.ToLower(strings.TrimSpace(effect.SkillName))
		if skillNameKey == "" || effect.SkillProb == 0 {
			effect.SkillName = ""
			effect.SkillProb = 0
		} else if exactName, ok := skillNames[skillNameKey]; ok {
			effect.SkillName = exactName
		} else {
			effect.SkillName = ""
			effect.SkillProb = 0
		}

		hasStat := effect.Stat != "" && effect.Stat != "none" && effect.Bonus != 0
		hasSkill := effect.SkillName != "" && effect.SkillProb > 0
		if !hasStat && !hasSkill {
			effect.Stat = "power"
			effect.Bonus = 5
		}

		if !hasStat {
			effect.Stat = "none"
			effect.Bonus = 0
		}

		normalized = append(normalized, effect)
	}

	requiredCount := requiredItemEffectCountByRarity(rarity)
	if requiredCount <= 0 {
		return normalized
	}

	if len(normalized) > requiredCount {
		return normalized[:requiredCount]
	}

	for len(normalized) < requiredCount {
		fallbackIndex := len(normalized) + 1
		normalized = append(normalized, web.GeneratedItemEffect{
			Stat:  "power",
			Bonus: 5 * fallbackIndex,
		})
	}

	return normalized
}

func requiredItemEffectCountByRarity(rarity string) int {
	for index, value := range allowedRarityOrder {
		if rarity == value {
			return index + 1
		}
	}

	return 1
}
