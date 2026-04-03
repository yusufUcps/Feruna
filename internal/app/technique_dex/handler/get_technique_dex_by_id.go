package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueDexHandlerImpl) GetTechniqueDexByID(ctx echo.Context) error {
	techniqueDexID, err := parseTechniqueDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique dex id", err)
	}

	techniqueDex, err := h.TechniqueDexService.GetTechniqueDexByID(techniqueDexID)
	if err != nil {
		return handleTechniqueDexError(ctx, err, "technique dex not found")
	}

	return res.StatusOK(ctx, "success get technique dex by id", techniqueDex, nil)
}
