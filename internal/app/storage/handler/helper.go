package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseStorageID(ctx echo.Context) (uint, error) {
	storageIDParam := ctx.Param("id")
	storageID, err := strconv.ParseUint(storageIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid storage id")
	}

	return uint(storageID), nil
}

func handleStorageError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "storage for this user and item already exists" {
		return res.StatusAlreadyExist(ctx, "storage for this user and item already exists", err)
	}

	if err.Error() == "insufficient item quantity in storage" {
		return res.StatusBadRequest(ctx, "insufficient item quantity in storage", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
