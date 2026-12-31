package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *SkillDexHandlerImpl) GetSkillDexByID(ctx echo.Context) error {
	skillDexID, err := parseSkillDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid skill dex id", err)
	}

	skillDex, err := h.SkillDexService.GetSkillDexByID(skillDexID)
	if err != nil {
		return handleSkillDexError(ctx, err, "skill dex not found")
	}

	return res.StatusOK(ctx, "success get skill dex by id", skillDex, nil)
}
