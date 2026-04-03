package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *StorageHandlerImpl) CreateStorage(ctx echo.Context) error {
	request := new(web.CreateStorageRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	storage, err := h.StorageService.CreateStorage(request)
	if err != nil {
		return handleStorageError(ctx, err, "storage not found")
	}

	return res.StatusCreated(ctx, "success create storage", storage, nil)
}
