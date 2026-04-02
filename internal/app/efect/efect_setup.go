package efect

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yusufUcps/Feruna/internal/app/efect/handler"
	"github.com/yusufUcps/Feruna/internal/app/efect/repository"
	"github.com/yusufUcps/Feruna/internal/app/efect/routes"
	"github.com/yusufUcps/Feruna/internal/app/efect/service"
)

func EfectSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate) {
	effectRepository := repository.NewEffectRepository(db)
	effectService := service.NewEffectService(effectRepository)
	effectHandler := handler.NewEffectHandler(effectService, validate)
	effectRoutes := routes.NewEffectRoutes(e, effectHandler)

	effectRoutes.RegisterRoutes()
}
