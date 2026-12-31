package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *BeastHandlerImpl) GetBeastByID(ctx echo.Context) error {
	accountID, err := parseAccountID(ctx)
	if err != nil {
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	}

	beastID, err := parseBeastID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid beast id", err)
	}

	beast, err := h.BeastService.GetBeastByID(accountID, beastID)
	if err != nil {
		return handleBeastError(ctx, err, "beast not found")
	}

	return res.StatusOK(ctx, "success get beast by id", beast, nil)
}
