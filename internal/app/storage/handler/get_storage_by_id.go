package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *StorageHandlerImpl) GetStorageByID(ctx echo.Context) error {
	storageID, err := parseStorageID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid storage id", err)
	}

	storage, err := h.StorageService.GetStorageByID(storageID)
	if err != nil {
		return handleStorageError(ctx, err, "storage not found")
	}

	return res.StatusOK(ctx, "success get storage by id", storage, nil)
}
