package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *BeastHandlerImpl) UpdateSkillExperience(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	beastID, err := parseBeastID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid beast id", err)
	}

	skillID, err := parseSkillID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid skill id", err)
	}

	request := new(web.UpdateSkillExperienceRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	beast, err := h.BeastService.UpdateSkillExperience(accountID, beastID, skillID, request)
	if err != nil {
		return handleBeastError(ctx, err, "skill or beast not found")
	}

	return res.StatusOK(ctx, "success update beast skill experience", beast, nil)
}
