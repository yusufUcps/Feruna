package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/handler"
)

type BeastDexRoutes interface {
	RegisterRoutes()
}

type BeastDexRoutesImpl struct {
	Echo            *echo.Echo
	BeastDexHandler handler.BeastDexHandler
}

func NewBeastDexRoutes(e *echo.Echo, beastDexHandler handler.BeastDexHandler) BeastDexRoutes {
	return &BeastDexRoutesImpl{
		Echo:            e,
		BeastDexHandler: beastDexHandler,
	}
}
