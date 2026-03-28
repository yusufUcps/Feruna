package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/account/service"
)

type AccountHandler interface {
	RegisterAccount(ctx echo.Context) error
	Login(ctx echo.Context) error
	RefreshToken(ctx echo.Context) error
}

type AccountHandlerImpl struct {
	AccountService service.AccountService
	Validate       *validator.Validate
}

func NewAccountHandler(accountService service.AccountService, validate *validator.Validate) AccountHandler {
	return &AccountHandlerImpl{
		AccountService: accountService,
		Validate:       validate,
	}
}
