package handler

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *UserHandlerImpl) CheckUsernameAvailable(ctx echo.Context) error {
	username := ctx.QueryParam("username")
	if username == "" {
		return res.StatusBadRequest(ctx, "username is required", fmt.Errorf("username is required"))
	}

	isAvailable, err := h.UserService.CheckUsernameAvailable(username)
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success check username availability", map[string]any{
		"username":     username,
		"is_available": isAvailable,
	}, nil)
}
