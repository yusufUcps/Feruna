package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseBeastID(ctx echo.Context) (uint, error) {
	beastID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid beast id")
	}

	return uint(beastID), nil
}

func parseSkillID(ctx echo.Context) (uint, error) {
	skillID, err := strconv.ParseUint(ctx.Param("skillId"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid skill id")
	}

	return uint(skillID), nil
}

func parseAccountID(ctx echo.Context) (uint, error) {
	accountID, ok := ctx.Get("user_id").(uint)
	if ok {
		return accountID, nil
	}

	return 0, fmt.Errorf("unauthorized")
}

func handleBeastError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	switch err.Error() {
	case "beast does not belong to user":
		return res.StatusForbidden(ctx, "you dont have access to this beast", err)
	case "one or more skill dex not found or not linked to beast dex":
		return res.StatusBadRequest(ctx, "one or more skill dex not found or not linked to beast dex", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
