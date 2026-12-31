package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (o *OpenAiImpl) GenerateEvolveRecipe(ctx context.Context, request web.GenerateEvolveRecipeOpenAIRequest) (*web.GenerateBeastResponse, error) {
	if request.Beast == nil {
		return nil, fmt.Errorf("beast is required")
	}

	if len(request.Items) == 0 {
		return nil, fmt.Errorf("item list is required")
	}

	if strings.TrimSpace(request.Language) == "" {
		request.Language = "id"
	}

	contextPayload := struct {
		Beast interface{}                          `json:"beast"`
		Items []web.GenerateEvolveRecipeOpenAIItem `json:"items"`
	}{
		Beast: request.Beast,
		Items: request.Items,
	}

	rawContext, err := json.Marshal(contextPayload)
	if err != nil {
		return nil, err
	}

	description := fmt.Sprintf(
		"Evolve exactly one beast_dex from the provided evolution context. The result must be a believable evolution or mutation of the source beast, strongly based on the beast's current visual traits, species identity, rarity, quality, description, current beast dex, and owned skills. The used items can replace, merge, mutate, or transform the beast's old skills into new skills, and the final skill count must still follow the beast quality rule exactly. Skill mutation may come from one dominant item or from several items whose effects, descriptions, attributes, or embedded item skills interact with each other. If an item carries a skill, skill chance, combat effect, or description that suggests a technique, let that reshape one or more beast skills through mutation, inheritance, fusion, specialization, corruption, stabilization, or partial adaptation. The items may add attributes, alter weaknesses, mutate combat style, reshape the beast's body and aura, shift species traits, or change anatomy depending on their type, description, attributes, and effects. Use every item in the final concept and do not reduce any item to flavor text only. Item quantity and composition must control which item becomes dominant, which item becomes secondary, and which item only leaves a faint trace. The final evolution may combine more than two aspects at once when the composition supports it; do not artificially simplify a three-way or four-way combination into only two themes. If opposing elements appear together such as fire and ice, create a hybrid, unstable, or specially stabilized outcome instead of ignoring one of them. If items imply non-elemental changes such as species parts, relics, seeds, bones, armor, weapons, tools, machines, or artifacts, let them affect the final beast through body mutation, equipment fusion, carried gear, transformed limbs, altered silhouette, or a new species branch. For equipment-like items, explicitly decide whether the beast fuses with the item, grows body parts shaped like it, permanently wears it, or simply carries it after evolution. The evolved beast should not be weaker in overall concept than the source beast and should usually keep or increase its rarity. The evolved beast quality must increase exactly one tier from the source beast, unless it is already at the maximum tier; the required evolved quality is %s. The generated beast_dex.description must explicitly explain whether a mutation happens, whether the mutation is dominant, hybrid, controlled, partial, minimal, or multi-aspect, and it must clearly say if a small-quantity item fails to alter the beast significantly because its influence is too weak. The description must also summarize how each used item changes the beast, including when the effect is only a faint trace, cosmetic detail, gear adaptation, or failed mutation. It must also explain how the beast's skills are changed, which skill mutations come from which item or item combination, and whether the change is a full replacement, fusion, upgrade, or only a small modification. Influence summary: %s. Context JSON: %s. Language: %s.",
		request.TargetQuality,
		request.InfluenceSummary,
		string(rawContext),
		request.Language,
	)

	result, err := o.GenerateBeast(ctx, web.GenerateBeastRequest{
		Description: description,
		Language:    request.Language,
	})
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(request.TargetQuality) != "" {
		result.BeastDex.Quality = normalizeEnumValue(request.TargetQuality, allowedQualityOrder, "baby")
		normalizeSkillCountByQuality(result)
	}

	return result, nil
}
