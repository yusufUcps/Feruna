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
    "weakness_attributes": [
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
- The number of generated skills must follow the beast quality exactly:
  - baby=1
  - juvenile=2
  - adolescent=3
  - adult=4
  - elite=5
  - veteran=6
  - champion=7
  - apex=8
  - ascendant=9
  - eternal=10
- Do not generate fewer or more skills than the quality rule above.
- "beast_dex.description" must be long and highly detailed. A long paragraph is preferred.
- "beast_dex.description" must describe the beast's physical form in words (body shape, limbs, skin/fur/scales, face, aura, colors, size, posture, movement style, and distinctive visual traits).
- The description should be vivid and complete so a reader can clearly imagine the beast without seeing an image.
- Prioritize rich descriptive wording over brevity.
- "beast_dex.attributes" may contain more than one attribute when it fits the concept.
- "beast_dex.weakness_attributes" should list the elemental or thematic attributes this beast is weak against, and should usually differ from its main attributes.
- Skills may have attributes and may have effects.
- Skill attributes must be chosen to match the beast's main attributes, the skill type, and the behavior of the skill's effects.
- Combat-oriented skills must use combat-relevant attributes that stay aligned with the beast's main battle identity.
- Utility or non-combat skills may use non-battle attributes when appropriate, such as traversal, crafting, scouting, social, environmental, or exploration themes.
- If a generated skill attribute has the same meaning as an existing attribute, reuse that meaning instead of inventing a duplicate.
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
- If the user requests a number of skills that conflicts with the quality rule, the quality rule wins.`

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

	if request.SkillCount > len(allowedQualityOrder) {
		request.SkillCount = len(allowedQualityOrder)
	}

	if strings.TrimSpace(request.Language) == "" {
		request.Language = "id"
	}

	client := openai.NewClient(o.OpenAIConfig.ApiKey)
	userPrompt := fmt.Sprintf(
		"Description: %s\nPreferred skill count: %d\nLanguage: %s\nGenerate a very detailed and long beast_dex.description with rich visual wording.\nThe final skill count must still follow the quality tier rule exactly.\nReturn field values in the requested language when natural, but keep enum-like type values in English.",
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
	normalizeBeastAttributes(&result)
	normalizeEffectLines(&result)
	normalizeSkillRules(&result)
	normalizeSkillCountByQuality(&result)

	return &result, nil
}

func normalizeRarityAndQuality(result *web.GenerateBeastResponse) {
	result.BeastDex.Rarity = normalizeEnumValue(result.BeastDex.Rarity, allowedRarityOrder, "common")
	result.BeastDex.Quality = normalizeEnumValue(result.BeastDex.Quality, allowedQualityOrder, "baby")
}

func normalizeBeastAttributes(result *web.GenerateBeastResponse) {
	result.BeastDex.Attributes = uniqueAttributes(result.BeastDex.Attributes)
	result.BeastDex.WeaknessAttributes = uniqueAttributes(result.BeastDex.WeaknessAttributes)

	mainKeys := make(map[string]struct{}, len(result.BeastDex.Attributes))
	for _, attr := range result.BeastDex.Attributes {
		key := normalizeAttributeName(attr.Name)
		if key == "" {
			continue
		}
		mainKeys[key] = struct{}{}
	}

	filteredWeaknesses := make([]domain.Attribute, 0, len(result.BeastDex.WeaknessAttributes))
	for _, attr := range result.BeastDex.WeaknessAttributes {
		key := normalizeAttributeName(attr.Name)
		if key == "" {
			continue
		}
		if _, exists := mainKeys[key]; exists {
			continue
		}
		filteredWeaknesses = append(filteredWeaknesses, attr)
	}
	result.BeastDex.WeaknessAttributes = filteredWeaknesses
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
	beastAttributes := uniqueAttributes(result.BeastDex.Attributes)
	beastAttributeNames := make([]string, 0, len(beastAttributes))
	beastAttributeByName := make(map[string]domain.Attribute, len(beastAttributes))
	for _, attr := range beastAttributes {
		key := normalizeAttributeName(attr.Name)
		if key == "" {
			continue
		}
		beastAttributeNames = append(beastAttributeNames, key)
		beastAttributeByName[key] = attr
	}

	for skillIndex := range result.BeastDex.SkillDexes {
		skill := &result.BeastDex.SkillDexes[skillIndex]
		skill.Attributes = uniqueAttributes(skill.Attributes)
		utilitySkill := isUtilitySkill(skill)

		resolvedSkillAttributes := make([]domain.Attribute, 0, len(skill.Attributes))
		resolvedSeen := make(map[string]struct{}, len(skill.Attributes))

		for _, attr := range skill.Attributes {
			key := normalizeAttributeName(attr.Name)
			if key == "" {
				continue
			}
			if utilitySkill {
				if _, exists := resolvedSeen[key]; exists {
					continue
				}
				resolvedSeen[key] = struct{}{}
				resolvedSkillAttributes = append(resolvedSkillAttributes, attr)
				continue
			}
			if beastAttr, ok := beastAttributeByName[key]; ok {
				if _, exists := resolvedSeen[key]; exists {
					continue
				}
				resolvedSeen[key] = struct{}{}
				resolvedSkillAttributes = append(resolvedSkillAttributes, beastAttr)
			}
		}

		if len(resolvedSkillAttributes) == 0 {
			if utilitySkill {
				resolvedSkillAttributes = append(resolvedSkillAttributes, inferUtilitySkillAttributes(skill)...)
			} else {
				inferredNames := inferSkillAttributeNames(skill, beastAttributeNames)
				for _, name := range inferredNames {
					if _, exists := resolvedSeen[name]; exists {
						continue
					}
					beastAttr, ok := beastAttributeByName[name]
					if !ok {
						continue
					}
					resolvedSeen[name] = struct{}{}
					resolvedSkillAttributes = append(resolvedSkillAttributes, beastAttr)
				}
			}
		}

		if !utilitySkill && len(resolvedSkillAttributes) == 0 && len(beastAttributes) > 0 {
			resolvedSkillAttributes = append(resolvedSkillAttributes, beastAttributes[0])
			if len(skill.Effects) > 0 && len(beastAttributes) > 1 {
				resolvedSkillAttributes = append(resolvedSkillAttributes, beastAttributes[1])
			}
		}
		skill.Attributes = resolvedSkillAttributes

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

func normalizeSkillCountByQuality(result *web.GenerateBeastResponse) {
	requiredCount := requiredSkillCountForQuality(result.BeastDex.Quality)
	if requiredCount <= 0 {
		requiredCount = 1
	}

	currentSkills := result.BeastDex.SkillDexes
	if len(currentSkills) > requiredCount {
		result.BeastDex.SkillDexes = currentSkills[:requiredCount]
		return
	}

	if len(currentSkills) == requiredCount {
		return
	}

	existingNames := make(map[string]struct{}, len(currentSkills))
	for _, skill := range currentSkills {
		key := strings.ToLower(strings.TrimSpace(skill.Name))
		if key == "" {
			continue
		}
		existingNames[key] = struct{}{}
	}

	for len(result.BeastDex.SkillDexes) < requiredCount {
		fallback := buildFallbackSkill(result, len(result.BeastDex.SkillDexes)+1)
		baseName := strings.ToLower(strings.TrimSpace(fallback.Name))
		if _, exists := existingNames[baseName]; exists {
			fallback.Name = fmt.Sprintf("%s %d", fallback.Name, len(result.BeastDex.SkillDexes)+1)
			baseName = strings.ToLower(strings.TrimSpace(fallback.Name))
		}
		existingNames[baseName] = struct{}{}
		result.BeastDex.SkillDexes = append(result.BeastDex.SkillDexes, fallback)
	}
}

func requiredSkillCountForQuality(quality string) int {
	normalizedQuality := normalizeEnumValue(quality, allowedQualityOrder, "baby")
	for i, item := range allowedQualityOrder {
		if item == normalizedQuality {
			return i + 1
		}
	}
	return 1
}

func buildFallbackSkill(result *web.GenerateBeastResponse, index int) domain.SkillDex {
	beastName := strings.TrimSpace(result.BeastDex.Name)
	if beastName == "" {
		beastName = "Beast"
	}

	primaryAttributeName := ""
	primaryAttributeDescription := ""
	if len(result.BeastDex.Attributes) > 0 {
		primaryAttributeName = strings.TrimSpace(result.BeastDex.Attributes[0].Name)
		primaryAttributeDescription = strings.TrimSpace(result.BeastDex.Attributes[0].Description)
	}

	power := result.BeastDex.BasePower
	if power <= 0 {
		power = 10
	}
	power += index * 5

	skillTypeCycle := []string{"active", "passive", "support", "reaction", "ultimate"}
	skillType := skillTypeCycle[(index-1)%len(skillTypeCycle)]

	description := fmt.Sprintf("A fallback %s skill manifested by %s to keep the generated skill count aligned with its quality tier.", skillType, beastName)
	attributes := []domain.Attribute{}
	if primaryAttributeName != "" {
		attributes = append(attributes, domain.Attribute{
			Name:        primaryAttributeName,
			Description: primaryAttributeDescription,
		})
	}

	return domain.SkillDex{
		Name:        fmt.Sprintf("%s Technique %d", beastName, index),
		Description: description,
		Type:        skillType,
		Cost:        max(0, index*5),
		Power:       power,
		Attributes:  uniqueAttributes(attributes),
		Effects:     []domain.Effect{},
	}
}

func uniqueAttributes(attributes []domain.Attribute) []domain.Attribute {
	unique := make([]domain.Attribute, 0, len(attributes))
	seen := make(map[string]struct{}, len(attributes))
	for _, attr := range attributes {
		name := strings.TrimSpace(attr.Name)
		key := normalizeAttributeName(name)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		attr.Name = name
		attr.Description = strings.TrimSpace(attr.Description)
		unique = append(unique, attr)
	}
	return unique
}

func inferSkillAttributeNames(skill *domain.SkillDex, beastAttributeNames []string) []string {
	matched := make([]string, 0, len(beastAttributeNames))
	textPool := strings.ToLower(strings.TrimSpace(skill.Name + " " + skill.Description + " " + skill.Type))
	for _, effect := range skill.Effects {
		textPool += " " + strings.ToLower(strings.TrimSpace(effect.Name+" "+effect.Description+" "+effect.Type+" "+effect.Stat))
	}

	for _, attrName := range beastAttributeNames {
		if attrName != "" && strings.Contains(textPool, attrName) {
			matched = append(matched, attrName)
		}
	}

	if len(matched) > 0 {
		return matched
	}

	if len(skill.Effects) > 0 && len(beastAttributeNames) > 0 {
		limit := min(len(beastAttributeNames), 2)
		return beastAttributeNames[:limit]
	}

	if len(beastAttributeNames) > 0 {
		return beastAttributeNames[:1]
	}

	return nil
}

func inferUtilitySkillAttributes(skill *domain.SkillDex) []domain.Attribute {
	candidates := uniqueAttributes(skill.Attributes)
	if len(candidates) > 0 {
		return candidates
	}

	textPool := strings.ToLower(strings.TrimSpace(skill.Name + " " + skill.Description + " " + skill.Type))
	for _, effect := range skill.Effects {
		textPool += " " + strings.ToLower(strings.TrimSpace(effect.Name+" "+effect.Description+" "+effect.Type+" "+effect.Stat))
	}

	type keywordGroup struct {
		name        string
		description string
		keywords    []string
	}

	groups := []keywordGroup{
		{name: "scouting", description: "Berhubungan dengan pelacakan, pengintaian, atau pencarian informasi di luar pertempuran.", keywords: []string{"scout", "tracking", "track", "vision", "detect", "search", "intel", "map", "radar"}},
		{name: "mobility", description: "Berhubungan dengan perjalanan, perpindahan, atau menjelajah lingkungan di luar pertempuran.", keywords: []string{"travel", "traverse", "glide", "fly", "dash", "climb", "swim", "cross", "mobility"}},
		{name: "crafting", description: "Berhubungan dengan meracik, membangun, mengolah, atau memproduksi sesuatu di luar pertempuran.", keywords: []string{"craft", "forge", "brew", "cook", "build", "harvest", "gather", "refine"}},
		{name: "survival", description: "Berhubungan dengan bertahan hidup, adaptasi lingkungan, perlindungan cuaca, atau kebutuhan perjalanan.", keywords: []string{"survival", "camp", "shelter", "weather", "adapt", "endure", "sustain", "resource"}},
		{name: "social", description: "Berhubungan dengan interaksi sosial, komunikasi, negosiasi, atau pengaruh non-tempur.", keywords: []string{"social", "speak", "charm", "negotiate", "command", "signal", "communicate", "diplomacy"}},
		{name: "utility", description: "Berhubungan dengan fungsi bantu umum yang tidak terikat langsung pada pertempuran.", keywords: []string{"utility", "support", "assist", "helper", "tool", "service"}},
	}

	inferred := make([]domain.Attribute, 0, 2)
	for _, group := range groups {
		for _, keyword := range group.keywords {
			if !strings.Contains(textPool, keyword) {
				continue
			}
			inferred = append(inferred, domain.Attribute{
				Name:        group.name,
				Description: group.description,
			})
			break
		}
	}

	if len(inferred) == 0 && hasUtilityEffect(skill) {
		inferred = append(inferred, domain.Attribute{
			Name:        "utility",
			Description: "Berhubungan dengan fungsi bantu umum yang tidak terikat langsung pada pertempuran.",
		})
	}

	return uniqueAttributes(inferred)
}

func isUtilitySkill(skill *domain.SkillDex) bool {
	if skill == nil {
		return false
	}

	if hasCombatEffect(skill) || skill.Power > 0 {
		return false
	}

	skillType := strings.ToLower(strings.TrimSpace(skill.Type))
	if skillType == "support" || skillType == "passive" {
		return hasUtilityEffect(skill) || strings.Contains(strings.ToLower(skill.Description), "utility")
	}

	return hasUtilityEffect(skill)
}

func hasCombatEffect(skill *domain.SkillDex) bool {
	for _, effect := range skill.Effects {
		switch strings.ToLower(strings.TrimSpace(effect.Type)) {
		case "damage", "buff", "debuff", "heal", "shield", "control":
			return true
		}
	}
	return false
}

func hasUtilityEffect(skill *domain.SkillDex) bool {
	for _, effect := range skill.Effects {
		if strings.ToLower(strings.TrimSpace(effect.Type)) == "utility" {
			return true
		}
	}
	return false
}

func normalizeAttributeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
