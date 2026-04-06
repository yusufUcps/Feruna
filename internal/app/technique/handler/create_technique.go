package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *TechniqueHandlerImpl) CreateTechnique(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	request := new(web.CreateTechniqueRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	technique, err := h.TechniqueService.CreateTechnique(accountID, request)
	if err != nil {
		return handleTechniqueError(ctx, err, "technique dex not found")
	}

	return res.StatusCreated(ctx, "success create technique", technique, nil)
}
