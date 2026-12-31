package handler

import (
	"errors"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
	"gorm.io/gorm"
)

func (h *AccountHandlerImpl) RefreshToken(ctx echo.Context) error {
	request := new(web.AccessTokenRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	response, err := h.AccountService.RefreshToken(request)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return res.StatusUnauthorized(ctx, "invalid refresh token", err)
		}

		return res.StatusUnauthorized(ctx, "invalid refresh token", err)
	}

	return res.StatusOK(ctx, "success refresh token", response, nil)
}
