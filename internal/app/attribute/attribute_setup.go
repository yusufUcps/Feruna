package attribute

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yusufUcps/Feruna/internal/app/attribute/handler"
	"github.com/yusufUcps/Feruna/internal/app/attribute/repository"
	"github.com/yusufUcps/Feruna/internal/app/attribute/routes"
	"github.com/yusufUcps/Feruna/internal/app/attribute/service"
)

func AttributeSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate) {
	attributeRepository := repository.NewAttributeRepository(db)
	attributeService := service.NewAttributeService(attributeRepository)
	attributeHandler := handler.NewAttributeHandler(attributeService, validate)
	attributeRoutes := routes.NewAttributeRoutes(e, attributeHandler)

	attributeRoutes.RegisterRoutes()
}
