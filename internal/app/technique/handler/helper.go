package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseTechniqueID(ctx echo.Context) (uint, error) {
	techniqueID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid technique id")
	}

	return uint(techniqueID), nil
}

func parseAccountID(ctx echo.Context) (uint, error) {
	accountID, ok := ctx.Get("user_id").(uint)
	if ok {
		return accountID, nil
	}

	return 0, fmt.Errorf("unauthorized")
}

func handleTechniqueError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "technique does not belong to user" {
		return res.StatusForbidden(ctx, "you dont have access to this technique", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
