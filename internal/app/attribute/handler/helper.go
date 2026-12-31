package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"gorm.io/gorm"
)

func parseAttributeID(ctx echo.Context) (uint, error) {
	attributeIDParam := ctx.Param("id")
	attributeID, err := strconv.ParseUint(attributeIDParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid attribute id")
	}

	return uint(attributeID), nil
}

func handleAttributeError(ctx echo.Context, err error, notFoundMessage string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return res.StatusNotFound(ctx, notFoundMessage, err)
	}

	if err.Error() == "attribute name already exists" {
		return res.StatusAlreadyExist(ctx, "attribute name already exists", err)
	}

	return res.StatusInternalServerError(ctx, "internal server error", err)
}
