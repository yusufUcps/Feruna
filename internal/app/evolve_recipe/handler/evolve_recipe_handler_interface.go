package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe/service"
)

type EvolveRecipeHandler interface {
	GenerateEvolveRecipe(ctx echo.Context) error
	GetEvolveRecipeByID(ctx echo.Context) error
}

type EvolveRecipeHandlerImpl struct {
	EvolveRecipeService service.EvolveRecipeService
	Validate            *validator.Validate
}

func NewEvolveRecipeHandler(evolveRecipeService service.EvolveRecipeService, validate *validator.Validate) EvolveRecipeHandler {
	return &EvolveRecipeHandlerImpl{
		EvolveRecipeService: evolveRecipeService,
		Validate:            validate,
	}
}
