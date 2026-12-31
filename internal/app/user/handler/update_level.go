package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *UserHandlerImpl) UpdateLevel(ctx echo.Context) error {
	userID, err := parseUserID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid user id", err)
	}

	request := new(web.UpdateLevelRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	user, err := h.UserService.UpdateLevel(userID, request)
	if err != nil {
		return handleUserError(ctx, err, "user not found")
	}

	return res.StatusOK(ctx, "success update user level", user, nil)
}
