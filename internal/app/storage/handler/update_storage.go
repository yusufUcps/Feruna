package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *StorageHandlerImpl) UpdateStorage(ctx echo.Context) error {
	storageID, err := parseStorageID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid storage id", err)
	}

	request := new(web.UpdateStorageRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	storage, err := h.StorageService.UpdateStorage(storageID, request)
	if err != nil {
		return handleStorageError(ctx, err, "storage not found")
	}

	return res.StatusOK(ctx, "success update storage", storage, nil)
}
