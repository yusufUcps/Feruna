package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueHandlerImpl) DeleteTechnique(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	techniqueID, err := parseTechniqueID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique id", err)
	}

	if err := h.TechniqueService.DeleteTechnique(accountID, techniqueID); err != nil {
		return handleTechniqueError(ctx, err, "technique not found")
	}

	return res.StatusOK(ctx, "success delete technique", nil, nil)
}
