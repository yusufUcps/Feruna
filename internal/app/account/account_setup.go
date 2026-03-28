package account

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yusufUcps/Feruna/internal/app/account/handler"
	"github.com/yusufUcps/Feruna/internal/app/account/repository"
	"github.com/yusufUcps/Feruna/internal/app/account/routes"
	"github.com/yusufUcps/Feruna/internal/app/account/service"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
)

func AccountSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, jwtService jwt.Jwt) {
	accountRepository := repository.NewAccountRepository(db)
	userRepo := userRepository.NewUserRepository(db)
	accountService := service.NewAccountService(db, accountRepository, userRepo, jwtService)
	accountHandler := handler.NewAccountHandler(accountService, validate)
	accountRoutes := routes.NewAccountRoutes(e, accountHandler)

	accountRoutes.RegisterRoutes()
}
