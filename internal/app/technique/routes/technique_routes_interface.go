package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/technique/handler"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

type TechniqueRoutes interface {
	RegisterRoutes()
}

type TechniqueRoutesImpl struct {
	Echo              *echo.Echo
	TechniqueHandler  handler.TechniqueHandler
	MiddlewareService middleware.Middleware
}

func NewTechniqueRoutes(e *echo.Echo, techniqueHandler handler.TechniqueHandler, middlewareService middleware.Middleware) TechniqueRoutes {
	return &TechniqueRoutesImpl{
		Echo:              e,
		TechniqueHandler:  techniqueHandler,
		MiddlewareService: middlewareService,
	}
}
