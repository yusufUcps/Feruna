package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *ItemRecipeHandlerImpl) GetItemRecipeByID(ctx echo.Context) error {
	itemRecipeID, err := parseItemRecipeID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid item recipe id", err)
	}

	result, err := h.ItemRecipeService.GetItemRecipeByID(itemRecipeID)
	if err != nil {
		return handleItemRecipeError(ctx, err, "item recipe not found")
	}

	return res.StatusOK(ctx, "success get item recipe by id", result, nil)
}
