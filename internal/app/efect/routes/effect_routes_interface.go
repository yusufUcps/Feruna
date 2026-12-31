package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/efect/handler"
)

type EffectRoutes interface {
	RegisterRoutes()
}

type EffectRoutesImpl struct {
	Echo          *echo.Echo
	EffectHandler handler.EffectHandler
}

func NewEffectRoutes(e *echo.Echo, effectHandler handler.EffectHandler) EffectRoutes {
	return &EffectRoutesImpl{
		Echo:          e,
		EffectHandler: effectHandler,
	}
}
