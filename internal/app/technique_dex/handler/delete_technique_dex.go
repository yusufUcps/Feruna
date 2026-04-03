package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueDexHandlerImpl) DeleteTechniqueDex(ctx echo.Context) error {
	techniqueDexID, err := parseTechniqueDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique dex id", err)
	}

	if err := h.TechniqueDexService.DeleteTechniqueDex(techniqueDexID); err != nil {
		return handleTechniqueDexError(ctx, err, "technique dex not found")
	}

	return res.StatusOK(ctx, "success delete technique dex", nil, nil)
}
