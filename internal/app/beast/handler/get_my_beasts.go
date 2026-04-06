package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *BeastHandlerImpl) GetMyBeasts(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	beasts, err := h.BeastService.GetMyBeasts(accountID)
	if err != nil {
		return handleBeastError(ctx, err, "beast not found")
	}

	return res.StatusOK(ctx, "success get my beasts", beasts, nil)
}
