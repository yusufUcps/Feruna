package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseBeastDexID(ctx echo.Context) (uint, error) {
	beastDexIDParam := ctx.Param("id")
	beastDexID, err := strconv.ParseUint(beastDexIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid beast dex id")
	}

	return uint(beastDexID), nil
}

func handleBeastDexError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "attribute name already exists" {
		return res.StatusAlreadyExist(ctx, "attribute name already exists", err)
	}

	if err.Error() == "one or more attributes not found" {
		return res.StatusBadRequest(ctx, "one or more attributes not found", err)
	}

	if err.Error() == "description is required" {
		return res.StatusBadRequest(ctx, "description is required", err)
	}

	if err.Error() == "OPENAI_API_KEY is not configured" {
		return res.StatusBadRequest(ctx, "OPENAI_API_KEY is not configured", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
