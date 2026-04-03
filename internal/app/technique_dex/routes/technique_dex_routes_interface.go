package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/handler"
)

type TechniqueDexRoutes interface {
	RegisterRoutes()
}

type TechniqueDexRoutesImpl struct {
	Echo                *echo.Echo
	TechniqueDexHandler handler.TechniqueDexHandler
}

func NewTechniqueDexRoutes(e *echo.Echo, techniqueDexHandler handler.TechniqueDexHandler) TechniqueDexRoutes {
	return &TechniqueDexRoutesImpl{
		Echo:                e,
		TechniqueDexHandler: techniqueDexHandler,
	}
}
