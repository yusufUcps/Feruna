package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/handler"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

type ItemRecipeRoutes interface {
	RegisterRoutes()
}

type ItemRecipeRoutesImpl struct {
	Echo              *echo.Echo
	ItemRecipeHandler handler.ItemRecipeHandler
	MiddlewareService middleware.Middleware
}

func NewItemRecipeRoutes(e *echo.Echo, itemRecipeHandler handler.ItemRecipeHandler, middlewareService middleware.Middleware) ItemRecipeRoutes {
	return &ItemRecipeRoutesImpl{
		Echo:              e,
		ItemRecipeHandler: itemRecipeHandler,
		MiddlewareService: middlewareService,
	}
}
