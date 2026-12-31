package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *SkillDexHandlerImpl) GetAllSkillDex(ctx echo.Context) error {
	skillDexes, err := h.SkillDexService.GetAllSkillDex()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all skill dex", skillDexes, nil)
}
