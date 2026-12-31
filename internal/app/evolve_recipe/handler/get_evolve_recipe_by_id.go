package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *EvolveRecipeHandlerImpl) GetEvolveRecipeByID(ctx echo.Context) error {
	evolveRecipeID, err := parseEvolveRecipeID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid evolve recipe id", err)
	}

	result, err := h.EvolveRecipeService.GetEvolveRecipeByID(evolveRecipeID)
	if err != nil {
		return handleEvolveRecipeError(ctx, err, "evolve recipe not found")
	}

	return res.StatusOK(ctx, "success get evolve recipe by id", result, nil)
}
