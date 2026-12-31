package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/account/handler"
)

type AccountRoutes interface {
	RegisterRoutes()
}

type AccountRoutesImpl struct {
	Echo           *echo.Echo
	AccountHandler handler.AccountHandler
}

func NewAccountRoutes(e *echo.Echo, accountHandler handler.AccountHandler) AccountRoutes {
	return &AccountRoutesImpl{
		Echo:           e,
		AccountHandler: accountHandler,
	}
}
