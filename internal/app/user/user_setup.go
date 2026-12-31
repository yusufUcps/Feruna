package user

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yusufUcps/Feruna/internal/app/user/handler"
	"github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/app/user/routes"
	"github.com/yusufUcps/Feruna/internal/app/user/service"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

func UserSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, middlewareService middleware.Middleware) {
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService, validate)
	userRoutes := routes.NewUserRoutes(e, userHandler, middlewareService)

	userRoutes.RegisterRoutes()
}
