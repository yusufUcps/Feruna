package beast

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/beast/handler"
	"github.com/yusufUcps/Feruna/internal/app/beast/repository"
	"github.com/yusufUcps/Feruna/internal/app/beast/routes"
	"github.com/yusufUcps/Feruna/internal/app/beast/service"
	skillrepository "github.com/yusufUcps/Feruna/internal/app/skill/repository"
	userrepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"gorm.io/gorm"
)

func BeastSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, middlewareService middleware.Middleware) {
	beastRepository := repository.NewBeastRepository(db)
	skillRepository := skillrepository.NewSkillRepository(db)
	userRepository := userrepository.NewUserRepository(db)
	beastService := service.NewBeastService(beastRepository, skillRepository, userRepository)
	beastHandler := handler.NewBeastHandler(beastService, validate)
	beastRoutes := routes.NewBeastRoutes(e, beastHandler, middlewareService)

	beastRoutes.RegisterRoutes()
}
