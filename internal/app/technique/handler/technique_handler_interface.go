package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/technique/service"
)

type TechniqueHandler interface {
	CreateTechnique(ctx echo.Context) error
	UpdateTechnique(ctx echo.Context) error
	UpdateTechniqueExperience(ctx echo.Context) error
	UpdateTechniqueLevel(ctx echo.Context) error
	DeleteTechnique(ctx echo.Context) error
	GetTechniqueByID(ctx echo.Context) error
	GetMyTechniques(ctx echo.Context) error
}

type TechniqueHandlerImpl struct {
	TechniqueService service.TechniqueService
	Validate         *validator.Validate
}

func NewTechniqueHandler(techniqueService service.TechniqueService, validate *validator.Validate) TechniqueHandler {
	return &TechniqueHandlerImpl{
		TechniqueService: techniqueService,
		Validate:         validate,
	}
}
