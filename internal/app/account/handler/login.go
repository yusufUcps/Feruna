package handler

import (
	"errors"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
	"gorm.io/gorm"
)

func (h *AccountHandlerImpl) Login(ctx echo.Context) error {
	request := new(web.LoginUserRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	response, err := h.AccountService.Login(request)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || err.Error() == "invalid email or password" {
			return res.StatusUnauthorized(ctx, "invalid email or password", err)
		}

		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success login", response, nil)
}
