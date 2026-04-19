package service

import (
	"context"
	"fmt"

	itemRecipeRepository "github.com/yusufUcps/Feruna/internal/app/item_recipe/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *ItemRecipeServiceImpl) GenerateItemRecipe(ctx context.Context, accountID uint, request *web.GenerateItemRecipeRequest) (*web.GenerateItemRecipeResponse, error) {
	user, err := s.UserRepository.GetUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	normalizedIngredients, err := normalizeIngredientRequests(request.Ingredients)
	if err != nil {
		return nil, err
	}

	technique, err := s.TechniqueRepository.GetTechniqueByID(request.TechniqueID)
	if err != nil {
		return nil, err
	}

	if technique.UserID != user.ID {
		return nil, fmt.Errorf("technique does not belong to user")
	}

	storages := make([]domain.Storage, 0, len(normalizedIngredients))
	openAIIngredients := make([]web.GenerateItemRecipeOpenAIIngredient, 0, len(normalizedIngredients))
	openAIIngredientByItemDexID := make(map[uint]web.GenerateItemRecipeOpenAIIngredient, len(normalizedIngredients))
	for _, ingredient := range normalizedIngredients {
		storage, err := s.StorageRepository.GetStorageByUserAndItem(user.ID, ingredient.ItemDexID)
		if err != nil {
			return nil, err
		}

		if ingredient.Quantity > storage.Quantity {
			return nil, fmt.Errorf("insufficient item quantity in storage")
		}

		itemDex, err := s.ItemDexRepository.GetItemDexByID(storage.ItemDexID)
		if err != nil {
			return nil, err
		}

		storage.ItemDex = *itemDex
		storages = append(storages, *storage)
		openAIIngredient := web.GenerateItemRecipeOpenAIIngredient{
			ItemDexID:   storage.ItemDexID,
			Quantity:    ingredient.Quantity,
			Name:        storage.ItemDex.Name,
			Description: storage.ItemDex.Description,
			Type:        storage.ItemDex.Type,
			Rarity:      storage.ItemDex.Rarity,
			Attributes:  storage.ItemDex.Attributes,
			Effects:     storage.ItemDex.Effects,
		}
		openAIIngredients = append(openAIIngredients, openAIIngredient)
		openAIIngredientByItemDexID[storage.ItemDexID] = openAIIngredient
	}

	generated, err := s.OpenAI.GenerateItemRecipe(ctx, web.GenerateItemRecipeOpenAIRequest{
		Technique:   technique,
		Ingredients: openAIIngredients,
		Language:    request.Language,
	})
	if err != nil {
		return nil, err
	}

	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	attributeIDs, err := resolver.ResolveIDs(generated.ItemDex.Attributes)
	if err != nil {
		return nil, err
	}

	effects := make([]domain.ItemEffect, 0, len(generated.ItemDex.Effects))
	for _, generatedEffect := range generated.ItemDex.Effects {
		effect := domain.ItemEffect{
			Stat:      generatedEffect.Stat,
			Bonus:     generatedEffect.Bonus,
			SkillProb: generatedEffect.SkillProb,
		}
		effects = append(effects, effect)
	}

	itemDex := &domain.ItemDex{
		Image:       generated.ItemDex.Image,
		Name:        generated.ItemDex.Name,
		Description: generated.ItemDex.Description,
		Type:        generated.ItemDex.Type,
		Rarity:      generated.ItemDex.Rarity,
	}

	recipe := &domain.ItemRecipe{
		Name:        fmt.Sprintf("Resep %s", generated.ItemDex.Name),
		Description: buildRecipeDescription(generated.ItemDex.Name, technique.Name, normalizedIngredients, openAIIngredientByItemDexID),
		TechniqueID: technique.ID,
		CreatorID:   user.ID,
		IsPublic:    true,
	}

	ingredientRows := make([]domain.ItemIngredient, 0, len(normalizedIngredients))
	consumedStorages := make([]domain.Storage, 0, len(normalizedIngredients))
	consumedHistories := make([]domain.HistoryItems, 0, len(normalizedIngredients))

	storageByItemDexID := make(map[uint]domain.Storage, len(storages))
	for _, storage := range storages {
		storageByItemDexID[storage.ItemDexID] = storage
	}

	for _, ingredient := range normalizedIngredients {
		storage := storageByItemDexID[ingredient.ItemDexID]
		storage.Quantity -= ingredient.Quantity

		ingredientRows = append(ingredientRows, domain.ItemIngredient{
			ItemDexID: ingredient.ItemDexID,
			Quantity:  ingredient.Quantity,
		})
		consumedStorages = append(consumedStorages, domain.Storage{
			ID:        storage.ID,
			UserID:    storage.UserID,
			ItemDexID: storage.ItemDexID,
			Quantity:  storage.Quantity,
		})
		consumedHistories = append(consumedHistories, domain.HistoryItems{
			StorageID: storage.ID,
			Message:   fmt.Sprintf("used %d x %s to craft %s", ingredient.Quantity, storage.ItemDex.Name, generated.ItemDex.Name),
			Action:    "recipe_used",
			Quantity:  ingredient.Quantity,
		})
	}

	producedStorage := &domain.Storage{
		UserID:   user.ID,
		Quantity: 1,
	}

	params := &itemRecipeRepository.CreateGeneratedItemRecipeParams{
		ItemDex:           itemDex,
		AttributeIDs:      attributeIDs,
		Effects:           effects,
		Recipe:            recipe,
		Ingredients:       ingredientRows,
		ConsumedStorages:  consumedStorages,
		ConsumedHistories: consumedHistories,
		ProducedStorage:   producedStorage,
		ProducedHistory: &domain.HistoryItems{
			Message:  fmt.Sprintf("crafted 1 x %s from recipe %s", generated.ItemDex.Name, recipe.Name),
			Action:   "recipe_created",
			Quantity: 1,
		},
	}

	if err := s.ItemRecipeRepository.CreateGeneratedItemRecipe(params); err != nil {
		return nil, err
	}

	createdRecipe, err := s.ItemRecipeRepository.GetItemRecipeByID(recipe.ID)
	if err != nil {
		return nil, err
	}

	return &web.GenerateItemRecipeResponse{
		Recipe: *createdRecipe,
	}, nil
}
