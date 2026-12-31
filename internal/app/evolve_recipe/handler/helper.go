package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseAccountID(ctx echo.Context) (uint, error) {
	accountID, ok := ctx.Get("user_id").(uint)
	if ok {
		return accountID, nil
	}

	return 0, fmt.Errorf("unauthorized")
}

func parseEvolveRecipeID(ctx echo.Context) (uint, error) {
	evolveRecipeID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid evolve recipe id")
	}

	return uint(evolveRecipeID), nil
}

func handleEvolveRecipeError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	switch err.Error() {
	case "unauthorized":
		return res.StatusUnauthorized(ctx, "unauthorized", err)
	case "item list is required":
		return res.StatusBadRequest(ctx, "item list is required", err)
	case "item quantity must be greater than zero":
		return res.StatusBadRequest(ctx, "item quantity must be greater than zero", err)
	case "beast does not belong to user":
		return res.StatusForbidden(ctx, "you dont have access to this beast", err)
	case "insufficient item quantity in storage":
		return res.StatusBadRequest(ctx, "insufficient item quantity in storage", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
