package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *TechniqueDexHandlerImpl) UpdateTechniqueDex(ctx echo.Context) error {
	techniqueDexID, err := parseTechniqueDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique dex id", err)
	}

	request := new(web.UpdateTechniqueDexRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	techniqueDex, err := h.TechniqueDexService.UpdateTechniqueDex(techniqueDexID, request)
	if err != nil {
		return handleTechniqueDexError(ctx, err, "technique dex not found")
	}

	return res.StatusOK(ctx, "success update technique dex", techniqueDex, nil)
}
