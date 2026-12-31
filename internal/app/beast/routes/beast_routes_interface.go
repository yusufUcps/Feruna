package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/beast/handler"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

type BeastRoutes interface {
	RegisterRoutes()
}

type BeastRoutesImpl struct {
	Echo              *echo.Echo
	BeastHandler      handler.BeastHandler
	MiddlewareService middleware.Middleware
}

func NewBeastRoutes(e *echo.Echo, beastHandler handler.BeastHandler, middlewareService middleware.Middleware) BeastRoutes {
	return &BeastRoutesImpl{
		Echo:              e,
		BeastHandler:      beastHandler,
		MiddlewareService: middlewareService,
	}
}
