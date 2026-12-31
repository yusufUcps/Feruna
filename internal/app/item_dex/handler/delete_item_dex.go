package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *ItemDexHandlerImpl) DeleteItemDex(ctx echo.Context) error {
	itemDexID, err := parseItemDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid item dex id", err)
	}

	if err := h.ItemDexService.DeleteItemDex(itemDexID); err != nil {
		return handleItemDexError(ctx, err, "item dex not found")
	}

	return res.StatusOK(ctx, "success delete item dex", nil, nil)
}
