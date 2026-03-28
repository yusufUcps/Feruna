package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/user/handler"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

type UserRoutes interface {
	RegisterRoutes()
}

type UserRoutesImpl struct {
	Echo              *echo.Echo
	UserHandler       handler.UserHandler
	MiddlewareService middleware.Middleware
}

func NewUserRoutes(e *echo.Echo, userHandler handler.UserHandler, middlewareService middleware.Middleware) UserRoutes {
	return &UserRoutesImpl{
		Echo:              e,
		UserHandler:       userHandler,
		MiddlewareService: middlewareService,
	}
}
