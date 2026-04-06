package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *BeastHandlerImpl) UpdateBeastExperience(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	beastID, err := parseBeastID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid beast id", err)
	}

	request := new(web.UpdateBeastExperienceRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	beast, err := h.BeastService.UpdateBeastExperience(accountID, beastID, request)
	if err != nil {
		return handleBeastError(ctx, err, "beast not found")
	}

	return res.StatusOK(ctx, "success update beast experience", beast, nil)
}
