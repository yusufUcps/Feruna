package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *TechniqueDexHandlerImpl) GetAllTechniqueDex(ctx echo.Context) error {
	techniqueDexes, err := h.TechniqueDexService.GetAllTechniqueDex()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all technique dex", techniqueDexes, nil)
}
