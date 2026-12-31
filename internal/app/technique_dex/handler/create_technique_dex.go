package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *TechniqueDexHandlerImpl) CreateTechniqueDex(ctx echo.Context) error {
	request := new(web.CreateTechniqueDexRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	techniqueDex, err := h.TechniqueDexService.CreateTechniqueDex(request)
	if err != nil {
		return handleTechniqueDexError(ctx, err, "technique dex not found")
	}

	return res.StatusCreated(ctx, "success create technique dex", techniqueDex, nil)
}
