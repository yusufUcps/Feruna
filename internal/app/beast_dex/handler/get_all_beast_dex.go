package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *BeastDexHandlerImpl) GetAllBeastDex(ctx echo.Context) error {
	beastDexes, err := h.BeastDexService.GetAllBeastDex()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all beast dex", beastDexes, nil)
}
