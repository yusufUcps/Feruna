package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *AttributeHandlerImpl) UpdateAttribute(ctx echo.Context) error {
	attributeID, err := parseAttributeID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid attribute id", err)
	}

	request := new(web.UpdateAttributeRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	attribute, err := h.AttributeService.UpdateAttribute(attributeID, request)
	if err != nil {
		return handleAttributeError(ctx, err, "attribute not found")
	}

	return res.StatusOK(ctx, "success update attribute", attribute, nil)
}
