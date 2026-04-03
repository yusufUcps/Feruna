package itemdex

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	effectRepository "github.com/yusufUcps/Feruna/internal/app/efect/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/handler"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/routes"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/service"
	skillDexRepository "github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func ItemDexSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAI openai.OpenAi) {
	itemDexRepository := repository.NewItemDexRepository(db)
	attrRepository := attributeRepository.NewAttributeRepository(db)
	skillRepository := skillDexRepository.NewSkillDexRepository(db)
	effectRepo := effectRepository.NewEffectRepository(db)
	itemDexService := service.NewItemDexService(itemDexRepository, attrRepository, skillRepository, effectRepo, openAI)
	itemDexHandler := handler.NewItemDexHandler(itemDexService, validate)
	itemDexRoutes := routes.NewItemDexRoutes(e, itemDexHandler)

	itemDexRoutes.RegisterRoutes()
}
