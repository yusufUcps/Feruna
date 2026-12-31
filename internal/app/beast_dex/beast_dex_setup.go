package beastdex

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/handler"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/routes"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/service"
	effectRepository "github.com/yusufUcps/Feruna/internal/app/efect/repository"
	skillDexRepository "github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func BeastDexSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAi openai.OpenAi) {
	beastDexRepository := repository.NewBeastDexRepository(db)
	attrRepository := attributeRepository.NewAttributeRepository(db)
	skillRepository := skillDexRepository.NewSkillDexRepository(db)
	effectRepo := effectRepository.NewEffectRepository(db)
	beastDexService := service.NewBeastDexService(beastDexRepository, attrRepository, skillRepository, effectRepo, openAi)
	beastDexHandler := handler.NewBeastDexHandler(beastDexService, validate)
	beastDexRoutes := routes.NewBeastDexRoutes(e, beastDexHandler)

	beastDexRoutes.RegisterRoutes()
}
