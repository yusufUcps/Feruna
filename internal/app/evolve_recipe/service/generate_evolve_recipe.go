package service

import (
	"context"
	"fmt"
	"strings"

	evolveRecipeRepository "github.com/yusufUcps/Feruna/internal/app/evolve_recipe/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *EvolveRecipeServiceImpl) GenerateEvolveRecipe(ctx context.Context, accountID uint, request *web.GenerateEvolveRecipeRequest) (*web.GenerateEvolveRecipeResponse, error) {
	user, err := s.UserRepository.GetUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	beast, err := s.BeastRepository.GetBeastByID(request.BeastID)
	if err != nil {
		return nil, err
	}

	if beast.UserID != user.ID {
		return nil, fmt.Errorf("beast does not belong to user")
	}

	normalizedItems, err := normalizeEvolveItems(request.Items)
	if err != nil {
		return nil, err
	}

	openAIItems := make([]web.GenerateEvolveRecipeOpenAIItem, 0, len(normalizedItems))
	itemByDex := make(map[uint]web.GenerateEvolveRecipeOpenAIItem, len(normalizedItems))
	storageByDex := make(map[uint]domain.Storage, len(normalizedItems))

	for _, item := range normalizedItems {
		storage, err := s.StorageRepository.GetStorageByUserAndItem(user.ID, item.ItemDexID)
		if err != nil {
			return nil, err
		}

		if item.Quantity > storage.Quantity {
			return nil, fmt.Errorf("insufficient item quantity in storage")
		}

		itemPayload := web.GenerateEvolveRecipeOpenAIItem{
			ItemDexID:   storage.ItemDexID,
			Quantity:    item.Quantity,
			Name:        storage.ItemDex.Name,
			Description: storage.ItemDex.Description,
			Type:        storage.ItemDex.Type,
			Rarity:      storage.ItemDex.Rarity,
			Attributes:  storage.ItemDex.Attributes,
			Effects:     storage.ItemDex.Effects,
		}

		openAIItems = append(openAIItems, itemPayload)
		itemByDex[item.ItemDexID] = itemPayload
		storageByDex[item.ItemDexID] = *storage
	}

	influenceSummary := buildEvolveInfluenceSummary(openAIItems)
	targetQuality := nextEvolveQuality(beast.Quality)

	generated, err := s.OpenAI.GenerateEvolveRecipe(ctx, web.GenerateEvolveRecipeOpenAIRequest{
		Beast:            beast,
		Items:            openAIItems,
		TargetQuality:    targetQuality,
		InfluenceSummary: influenceSummary,
		Language:         request.Language,
	})
	if err != nil {
		return nil, err
	}

	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	attributeIDs, err := resolver.ResolveIDs(generated.BeastDex.Attributes)
	if err != nil {
		return nil, err
	}

	weaknessAttributeIDs, err := resolver.ResolveIDs(generated.BeastDex.WeaknessAttributes)
	if err != nil {
		return nil, err
	}

	generatedSkills, err := mapGeneratedSkills(resolver, generated.BeastDex.SkillDexes)
	if err != nil {
		return nil, err
	}

	toDex := &domain.BeastDex{
		Image:          generated.BeastDex.Image,
		Name:           generated.BeastDex.Name,
		Species:        generated.BeastDex.Species,
		Rarity:         generated.BeastDex.Rarity,
		Quality:        generated.BeastDex.Quality,
		Description:    generated.BeastDex.Description,
		BaseHP:         generated.BeastDex.BaseHP,
		BaseEnergy:     generated.BeastDex.BaseEnergy,
		BasePower:      generated.BeastDex.BasePower,
		BaseResistance: generated.BeastDex.BaseResistance,
		BaseSpeed:      generated.BeastDex.BaseSpeed,
		BaseDefense:    generated.BeastDex.BaseDefense,
	}

	recipe := &domain.EvolveRecipe{
		Name:        fmt.Sprintf("Evolusi %s ke %s", beast.Name, generated.BeastDex.Name),
		Description: buildEvolveRecipeDescription(beast, generated.BeastDex.Name, normalizedItems, itemByDex, influenceSummary),
		CreatorID:   user.ID,
		BeastID:     beast.ID,
		FromDexID:   beast.BeastDexID,
		IsPublic:    true,
	}

	evolveItems := make([]domain.EvolveItem, 0, len(normalizedItems))
	consumedStorages := make([]domain.Storage, 0, len(normalizedItems))
	consumedHistories := make([]domain.HistoryItems, 0, len(normalizedItems))

	for _, item := range normalizedItems {
		storage := storageByDex[item.ItemDexID]
		storage.Quantity -= item.Quantity

		evolveItems = append(evolveItems, domain.EvolveItem{
			ItemDexID: item.ItemDexID,
			Quantity:  item.Quantity,
		})

		consumedStorages = append(consumedStorages, domain.Storage{
			ID:        storage.ID,
			UserID:    storage.UserID,
			ItemDexID: storage.ItemDexID,
			Quantity:  storage.Quantity,
		})

		consumedHistories = append(consumedHistories, domain.HistoryItems{
			StorageID: storage.ID,
			Message:   fmt.Sprintf("used %d x %s to evolve %s into %s", item.Quantity, storage.ItemDex.Name, beast.Name, generated.BeastDex.Name),
			Action:    "evolve_used",
			Quantity:  item.Quantity,
		})
	}

	beastUpdate := &domain.Beast{
		ID:          beast.ID,
		UserID:      beast.UserID,
		Name:        generated.BeastDex.Name,
		Image:       generated.BeastDex.Image,
		Species:     generated.BeastDex.Species,
		Rarity:      generated.BeastDex.Rarity,
		Quality:     generated.BeastDex.Quality,
		Description: generated.BeastDex.Description,
		Level:       beast.Level,
		Experience:  beast.Experience,
		HP:          generated.BeastDex.BaseHP,
		Energy:      generated.BeastDex.BaseEnergy,
		Power:       generated.BeastDex.BasePower,
		Resistance:  generated.BeastDex.BaseResistance,
		Speed:       generated.BeastDex.BaseSpeed,
		Defense:     generated.BeastDex.BaseDefense,
	}

	params := &evolveRecipeRepository.CreateGeneratedEvolveRecipeParams{
		ToDex:                toDex,
		AttributeIDs:         attributeIDs,
		WeaknessAttributeIDs: weaknessAttributeIDs,
		SkillSpecs:           generatedSkills,
		Recipe:               recipe,
		Items:                evolveItems,
		BeastUpdate:          beastUpdate,
		OwnedSkills:          buildOwnedSkillsFromGenerated(generatedSkills),
		ConsumedStorages:     consumedStorages,
		ConsumedHistories:    consumedHistories,
	}

	if err := s.EvolveRecipeRepository.CreateGeneratedEvolveRecipe(params); err != nil {
		return nil, err
	}

	createdRecipe, err := s.EvolveRecipeRepository.GetEvolveRecipeByID(recipe.ID)
	if err != nil {
		return nil, err
	}

	return &web.GenerateEvolveRecipeResponse{
		Recipe: *createdRecipe,
	}, nil
}

var evolveQualityOrder = []string{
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

func nextEvolveQuality(current string) string {
	normalized := strings.ToLower(strings.TrimSpace(current))
	for index, quality := range evolveQualityOrder {
		if normalized != quality {
			continue
		}
		if index == len(evolveQualityOrder)-1 {
			return quality
		}
		return evolveQualityOrder[index+1]
	}
	return evolveQualityOrder[0]
}
