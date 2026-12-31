package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *AttributeHandlerImpl) GetAttributeByID(ctx echo.Context) error {
	attributeID, err := parseAttributeID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid attribute id", err)
	}

	attribute, err := h.AttributeService.GetAttributeByID(attributeID)
	if err != nil {
		return handleAttributeError(ctx, err, "attribute not found")
	}

	return res.StatusOK(ctx, "success get attribute by id", attribute, nil)
}
