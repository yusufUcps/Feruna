package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe/handler"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

type EvolveRecipeRoutes interface {
	RegisterRoutes()
}

type EvolveRecipeRoutesImpl struct {
	Echo                *echo.Echo
	EvolveRecipeHandler handler.EvolveRecipeHandler
	MiddlewareService   middleware.Middleware
}

func NewEvolveRecipeRoutes(e *echo.Echo, evolveRecipeHandler handler.EvolveRecipeHandler, middlewareService middleware.Middleware) EvolveRecipeRoutes {
	return &EvolveRecipeRoutesImpl{
		Echo:                e,
		EvolveRecipeHandler: evolveRecipeHandler,
		MiddlewareService:   middlewareService,
	}
}
