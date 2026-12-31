package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/service"
)

type ItemDexHandler interface {
	CreateItemDex(ctx echo.Context) error
	UpdateItemDex(ctx echo.Context) error
	GenerateItemAndCreate(ctx echo.Context) error
	DeleteItemDex(ctx echo.Context) error
	GetItemDexByID(ctx echo.Context) error
	GetAllItemDex(ctx echo.Context) error
}

type ItemDexHandlerImpl struct {
	ItemDexService service.ItemDexService
	Validate       *validator.Validate
}

func NewItemDexHandler(itemDexService service.ItemDexService, validate *validator.Validate) ItemDexHandler {
	return &ItemDexHandlerImpl{
		ItemDexService: itemDexService,
		Validate:       validate,
	}
}
