package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueHandlerImpl) GetMyTechniques(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	techniques, err := h.TechniqueService.GetMyTechniques(accountID)
	if err != nil {
		return handleTechniqueError(ctx, err, "technique not found")
	}

	return res.StatusOK(ctx, "success get my techniques", techniques, nil)
}
