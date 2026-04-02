package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseEffectID(ctx echo.Context) (uint, error) {
	effectIDParam := ctx.Param("id")
	effectID, err := strconv.ParseUint(effectIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid effect id")
	}

	return uint(effectID), nil
}

func handleEffectError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "effect line not found" {
		return res.StatusNotFound(ctx, "effect line not found", err)
	}

	if err.Error() == "condition and line are required for new effect line" {
		return res.StatusBadRequest(ctx, "condition and line are required for new effect line", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
