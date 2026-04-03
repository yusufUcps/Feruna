package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *ItemDexHandlerImpl) GetAllItemDex(ctx echo.Context) error {
	itemDexes, err := h.ItemDexService.GetAllItemDex()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all item dex", itemDexes, nil)
}
