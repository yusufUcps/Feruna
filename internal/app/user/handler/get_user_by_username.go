package handler

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *UserHandlerImpl) GetUserByUsername(ctx echo.Context) error {
	username := ctx.Param("username")
	if username == "" {
		return res.StatusBadRequest(ctx, "username is required", fmt.Errorf("username is required"))
	}

	user, err := h.UserService.GetUserByUsername(username)
	if err != nil {
		return handleUserError(ctx, err, "user not found")
	}

	return res.StatusOK(ctx, "success get user by username", user, nil)
}
