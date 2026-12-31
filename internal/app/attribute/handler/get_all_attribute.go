package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *AttributeHandlerImpl) GetAllAttribute(ctx echo.Context) error {
	attributes, err := h.AttributeService.GetAllAttribute()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all attribute", attributes, nil)
}
