package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *BeastDexHandlerImpl) GenerateBeastAndCreate(ctx echo.Context) error {
	request := new(web.GenerateBeastRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	result, err := h.BeastDexService.GenerateBeastAndCreate(ctx.Request().Context(), request)
	if err != nil {
		return handleBeastDexError(ctx, err, "beast dex not found")
	}

	return res.StatusCreated(ctx, "success generate and create beast dex", result, nil)
}
