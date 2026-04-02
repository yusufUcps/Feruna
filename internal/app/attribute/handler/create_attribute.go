package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *AttributeHandlerImpl) CreateAttribute(ctx echo.Context) error {
	request := new(web.CreateAttributeRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	attribute, err := h.AttributeService.CreateAttribute(request)
	if err != nil {
		return handleAttributeError(ctx, err, "attribute not found")
	}

	return res.StatusCreated(ctx, "success create attribute", attribute, nil)
}
