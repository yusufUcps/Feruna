package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseUserID(ctx echo.Context) (uint, error) {
	userIDParam := ctx.Param("id")
	userID, err := strconv.ParseUint(userIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid user id")
	}

	return uint(userID), nil
}

func handleUserError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "username already exists" {
		return res.StatusAlreadyExist(ctx, "username already exists", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
