package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseSkillDexID(ctx echo.Context) (uint, error) {
	skillDexIDParam := ctx.Param("id")
	skillDexID, err := strconv.ParseUint(skillDexIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid skill dex id")
	}

	return uint(skillDexID), nil
}

func handleSkillDexError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "one or more attributes not found" {
		return res.StatusBadRequest(ctx, "one or more attributes not found", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
