package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *EffectHandlerImpl) CreateEffect(ctx echo.Context) error {
	request := new(web.CreateEffectRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	effect, err := h.EffectService.CreateEffect(request)
	if err != nil {
		return handleEffectError(ctx, err, "effect not found")
	}

	return res.StatusCreated(ctx, "success create effect", effect, nil)
}
