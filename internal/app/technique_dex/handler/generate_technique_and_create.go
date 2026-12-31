package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *TechniqueDexHandlerImpl) GenerateTechniqueAndCreate(ctx echo.Context) error {
	request := new(web.GenerateTechniqueRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	result, err := h.TechniqueDexService.GenerateTechniqueAndCreate(ctx.Request().Context(), request)
	if err != nil {
		return handleTechniqueDexError(ctx, err, "technique dex not found")
	}

	return res.StatusCreated(ctx, "success generate and create technique dex", result, nil)
}
