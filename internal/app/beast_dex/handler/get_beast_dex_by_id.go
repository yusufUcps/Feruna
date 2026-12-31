package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *BeastDexHandlerImpl) GetBeastDexByID(ctx echo.Context) error {
	beastDexID, err := parseBeastDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid beast dex id", err)
	}

	beastDex, err := h.BeastDexService.GetBeastDexByID(beastDexID)
	if err != nil {
		return handleBeastDexError(ctx, err, "beast dex not found")
	}

	return res.StatusOK(ctx, "success get beast dex by id", beastDex, nil)
}
