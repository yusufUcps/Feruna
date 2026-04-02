package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *SkillDexHandlerImpl) UpdateSkillDex(ctx echo.Context) error {
	skillDexID, err := parseSkillDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid skill dex id", err)
	}

	request := new(web.UpdateSkillDexRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	skillDex, err := h.SkillDexService.UpdateSkillDex(skillDexID, request)
	if err != nil {
		return handleSkillDexError(ctx, err, "skill dex not found")
	}

	return res.StatusOK(ctx, "success update skill dex", skillDex, nil)
}
