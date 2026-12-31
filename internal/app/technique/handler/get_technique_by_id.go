package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueHandlerImpl) GetTechniqueByID(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	techniqueID, err := parseTechniqueID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique id", err)
	}

	technique, err := h.TechniqueService.GetTechniqueByID(accountID, techniqueID)
	if err != nil {
		return handleTechniqueError(ctx, err, "technique not found")
	}

	return res.StatusOK(ctx, "success get technique by id", technique, nil)
}
