package itemrecipe

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	itemDexRepository "github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/handler"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/routes"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/service"
	storageRepository "github.com/yusufUcps/Feruna/internal/app/storage/repository"
	techniqueRepository "github.com/yusufUcps/Feruna/internal/app/technique/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func ItemRecipeSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAI openai.OpenAi, middlewareService middleware.Middleware) {
	itemRecipeRepository := repository.NewItemRecipeRepository(db)
	itemDexRepo := itemDexRepository.NewItemDexRepository(db)
	storageRepo := storageRepository.NewStorageRepository(db)
	techniqueRepo := techniqueRepository.NewTechniqueRepository(db)
	userRepo := userRepository.NewUserRepository(db)
	attributeRepo := attributeRepository.NewAttributeRepository(db)

	itemRecipeService := service.NewItemRecipeService(
		itemRecipeRepository,
		itemDexRepo,
		storageRepo,
		techniqueRepo,
		userRepo,
		attributeRepo,
		openAI,
	)
	itemRecipeHandler := handler.NewItemRecipeHandler(itemRecipeService, validate)
	itemRecipeRoutes := routes.NewItemRecipeRoutes(e, itemRecipeHandler, middlewareService)

	itemRecipeRoutes.RegisterRoutes()
}
