package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *StorageHandlerImpl) DeleteStorage(ctx echo.Context) error {
	storageID, err := parseStorageID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid storage id", err)
	}

	if err := h.StorageService.DeleteStorage(storageID); err != nil {
		return handleStorageError(ctx, err, "storage not found")
	}

	return res.StatusOK(ctx, "success delete storage", nil, nil)
}
