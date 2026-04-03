package techniquedex

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	attributeRepository "github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/handler"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/routes"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/service"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func TechniqueDexSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAI openai.OpenAi) {
	techniqueDexRepository := repository.NewTechniqueDexRepository(db)
	attributeRepo := attributeRepository.NewAttributeRepository(db)
	techniqueDexService := service.NewTechniqueDexService(techniqueDexRepository, attributeRepo, openAI)
	techniqueDexHandler := handler.NewTechniqueDexHandler(techniqueDexService, validate)
	techniqueDexRoutes := routes.NewTechniqueDexRoutes(e, techniqueDexHandler)

	techniqueDexRoutes.RegisterRoutes()
}
