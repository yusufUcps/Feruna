package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *UserHandlerImpl) GetAllUser(ctx echo.Context) error {
	users, err := h.UserService.GetAllUser()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all user", users, nil)
}
