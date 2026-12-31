package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *ItemDexHandlerImpl) GetItemDexByID(ctx echo.Context) error {
	itemDexID, err := parseItemDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid item dex id", err)
	}

	itemDex, err := h.ItemDexService.GetItemDexByID(itemDexID)
	if err != nil {
		return handleItemDexError(ctx, err, "item dex not found")
	}

	return res.StatusOK(ctx, "success get item dex by id", itemDex, nil)
}
