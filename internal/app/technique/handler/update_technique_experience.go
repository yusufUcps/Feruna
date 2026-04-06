package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *TechniqueHandlerImpl) UpdateTechniqueExperience(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	techniqueID, err := parseTechniqueID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid technique id", err)
	}

	request := new(web.UpdateTechniqueExperienceRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	technique, err := h.TechniqueService.UpdateTechniqueExperience(accountID, techniqueID, request)
	if err != nil {
		return handleTechniqueError(ctx, err, "technique not found")
	}

	return res.StatusOK(ctx, "success update technique experience", technique, nil)
}
