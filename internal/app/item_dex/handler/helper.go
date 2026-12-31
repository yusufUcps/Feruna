package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseItemDexID(ctx echo.Context) (uint, error) {
	itemDexIDParam := ctx.Param("id")
	itemDexID, err := strconv.ParseUint(itemDexIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid item dex id")
	}

	return uint(itemDexID), nil
}

func handleItemDexError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "one or more attributes not found" {
		return res.StatusBadRequest(ctx, "one or more attributes not found", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
