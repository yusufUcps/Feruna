package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *UserHandlerImpl) GetUserByID(ctx echo.Context) error {
	userID, err := parseUserID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid user id", err)
	}

	user, err := h.UserService.GetUserByID(userID)
	if err != nil {
		return handleUserError(ctx, err, "user not found")
	}

	return res.StatusOK(ctx, "success get user by id", user, nil)
}
