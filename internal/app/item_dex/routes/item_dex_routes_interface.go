package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/handler"
)

type ItemDexRoutes interface {
	RegisterRoutes()
}

type ItemDexRoutesImpl struct {
	Echo           *echo.Echo
	ItemDexHandler handler.ItemDexHandler
}

func NewItemDexRoutes(e *echo.Echo, itemDexHandler handler.ItemDexHandler) ItemDexRoutes {
	return &ItemDexRoutesImpl{
		Echo:           e,
		ItemDexHandler: itemDexHandler,
	}
}
