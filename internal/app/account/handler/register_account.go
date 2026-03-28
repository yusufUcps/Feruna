package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *AccountHandlerImpl) RegisterAccount(ctx echo.Context) error {
	request := new(web.RegisterUserRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	response, err := h.AccountService.RegisterAccount(request)
	if err != nil {
		if err.Error() == "email already exists" {
			return res.StatusAlreadyExist(ctx, "email already exists", err)
		}

		if err.Error() == "username already exists" {
			return res.StatusAlreadyExist(ctx, "username already exists", err)
		}

		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusCreated(ctx, "success register account", response, nil)
}
