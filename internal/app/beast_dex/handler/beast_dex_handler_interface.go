package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex/service"
)

type BeastDexHandler interface {
	CreateBeastDex(ctx echo.Context) error
	GetAllBeastDex(ctx echo.Context) error
	GetBeastDexByID(ctx echo.Context) error
	GenerateBeastAndCreate(ctx echo.Context) error
}

type BeastDexHandlerImpl struct {
	BeastDexService service.BeastDexService
	Validate        *validator.Validate
}

func NewBeastDexHandler(beastDexService service.BeastDexService, validate *validator.Validate) BeastDexHandler {
	return &BeastDexHandlerImpl{
		BeastDexService: beastDexService,
		Validate:        validate,
	}
}
