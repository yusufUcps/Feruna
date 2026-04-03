package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex/service"
)

type TechniqueDexHandler interface {
	CreateTechniqueDex(ctx echo.Context) error
	UpdateTechniqueDex(ctx echo.Context) error
	GenerateTechniqueAndCreate(ctx echo.Context) error
	DeleteTechniqueDex(ctx echo.Context) error
	GetTechniqueDexByID(ctx echo.Context) error
	GetAllTechniqueDex(ctx echo.Context) error
}

type TechniqueDexHandlerImpl struct {
	TechniqueDexService service.TechniqueDexService
	Validate            *validator.Validate
}

func NewTechniqueDexHandler(techniqueDexService service.TechniqueDexService, validate *validator.Validate) TechniqueDexHandler {
	return &TechniqueDexHandlerImpl{
		TechniqueDexService: techniqueDexService,
		Validate:            validate,
	}
}
