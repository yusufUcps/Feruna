package technique

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/technique/handler"
	"github.com/yusufUcps/Feruna/internal/app/technique/repository"
	"github.com/yusufUcps/Feruna/internal/app/technique/routes"
	"github.com/yusufUcps/Feruna/internal/app/technique/service"
	userrepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"gorm.io/gorm"
)

func TechniqueSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, middlewareService middleware.Middleware) {
	techniqueRepository := repository.NewTechniqueRepository(db)
	userRepository := userrepository.NewUserRepository(db)
	techniqueService := service.NewTechniqueService(techniqueRepository, userRepository)
	techniqueHandler := handler.NewTechniqueHandler(techniqueService, validate)
	techniqueRoutes := routes.NewTechniqueRoutes(e, techniqueHandler, middlewareService)

	techniqueRoutes.RegisterRoutes()
}
