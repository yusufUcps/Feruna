package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe/service"
)

type ItemRecipeHandler interface {
	GenerateItemRecipe(ctx echo.Context) error
	GetItemRecipeByID(ctx echo.Context) error
}

type ItemRecipeHandlerImpl struct {
	ItemRecipeService service.ItemRecipeService
	Validate          *validator.Validate
}

func NewItemRecipeHandler(itemRecipeService service.ItemRecipeService, validate *validator.Validate) ItemRecipeHandler {
	return &ItemRecipeHandlerImpl{
		ItemRecipeService: itemRecipeService,
		Validate:          validate,
	}
}
