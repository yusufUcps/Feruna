package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseTechniqueDexID(ctx echo.Context) (uint, error) {
	techniqueDexIDParam := ctx.Param("id")
	techniqueDexID, err := strconv.ParseUint(techniqueDexIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid technique dex id")
	}

	return uint(techniqueDexID), nil
}

func handleTechniqueDexError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "one or more attributes not found" {
		return res.StatusBadRequest(ctx, "one or more attributes not found", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
