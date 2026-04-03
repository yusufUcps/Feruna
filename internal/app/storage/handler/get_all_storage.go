package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (h *StorageHandlerImpl) GetAllStorage(ctx echo.Context) error {
	storages, err := h.StorageService.GetAllStorage()
	if err != nil {
		return res.StatusInternalServerError(ctx, "internal server error", err)
	}

	return res.StatusOK(ctx, "success get all storage", storages, nil)
}
