package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *AttributeHandlerImpl) DeleteAttribute(ctx echo.Context) error {
	attributeID, err := parseAttributeID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid attribute id", err)
	}

	if err := h.AttributeService.DeleteAttribute(attributeID); err != nil {
		return handleAttributeError(ctx, err, "attribute not found")
	}

	return res.StatusOK(ctx, "success delete attribute", nil, nil)
}
