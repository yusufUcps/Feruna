package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *ItemDexHandlerImpl) GenerateItemAndCreate(ctx echo.Context) error {
	request := new(web.GenerateItemRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	result, err := h.ItemDexService.GenerateItemAndCreate(ctx.Request().Context(), request)
	if err != nil {
		return handleItemDexError(ctx, err, "item dex not found")
	}

	return res.StatusCreated(ctx, "success generate and create item dex", result, nil)
}
