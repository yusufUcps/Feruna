package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *ItemDexHandlerImpl) UpdateItemDex(ctx echo.Context) error {
	itemDexID, err := parseItemDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid item dex id", err)
	}

	request := new(web.UpdateItemDexRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	itemDex, err := h.ItemDexService.UpdateItemDex(itemDexID, request)
	if err != nil {
		return handleItemDexError(ctx, err, "item dex not found")
	}

	return res.StatusOK(ctx, "success update item dex", itemDex, nil)
}
