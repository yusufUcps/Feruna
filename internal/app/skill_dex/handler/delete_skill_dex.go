package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *SkillDexHandlerImpl) DeleteSkillDex(ctx echo.Context) error {
	skillDexID, err := parseSkillDexID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid skill dex id", err)
	}

	if err := h.SkillDexService.DeleteSkillDex(skillDexID); err != nil {
		return handleSkillDexError(ctx, err, "skill dex not found")
	}

	return res.StatusOK(ctx, "success delete skill dex", nil, nil)
}
