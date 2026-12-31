package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *SkillDexHandlerImpl) CreateSkillDex(ctx echo.Context) error {
	request := new(web.CreateSkillDexRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	skillDex, err := h.SkillDexService.CreateSkillDex(request)
	if err != nil {
		return handleSkillDexError(ctx, err, "skill dex not found")
	}

	return res.StatusCreated(ctx, "success create skill dex", skillDex, nil)
}
