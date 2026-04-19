package evolverecipe

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	beastRepository "github.com/yusufUcps/Feruna/internal/app/beast/repository"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe/handler"
	evolveRecipeRepository "github.com/yusufUcps/Feruna/internal/app/evolve_recipe/repository"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe/routes"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe/service"
	skillRepository "github.com/yusufUcps/Feruna/internal/app/skill/repository"
	storageRepository "github.com/yusufUcps/Feruna/internal/app/storage/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func EvolveRecipeSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAI openai.OpenAi, middlewareService middleware.Middleware) {
	evolveRepo := evolveRecipeRepository.NewEvolveRecipeRepository(db)
	beastRepo := beastRepository.NewBeastRepository(db)
	skillRepo := skillRepository.NewSkillRepository(db)
	storageRepo := storageRepository.NewStorageRepository(db)
	userRepo := userRepository.NewUserRepository(db)
	attributeRepo := attributeRepository.NewAttributeRepository(db)

	evolveService := service.NewEvolveRecipeService(evolveRepo, beastRepo, skillRepo, storageRepo, userRepo, attributeRepo, openAI)
	evolveHandler := handler.NewEvolveRecipeHandler(evolveService, validate)
	evolveRoutes := routes.NewEvolveRecipeRoutes(e, evolveHandler, middlewareService)

	evolveRoutes.RegisterRoutes()
}
