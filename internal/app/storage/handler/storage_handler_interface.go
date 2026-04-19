package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/storage/service"
)

type StorageHandler interface {
	CreateStorage(ctx echo.Context) error
	UpdateStorage(ctx echo.Context) error
	UpdateStorageQuantity(ctx echo.Context) error
	UseStorage(ctx echo.Context) error
	DeleteStorage(ctx echo.Context) error
	GetStorageByID(ctx echo.Context) error
	GetAllStorage(ctx echo.Context) error
}

type StorageHandlerImpl struct {
	StorageService service.StorageService
	Validate       *validator.Validate
}

func NewStorageHandler(storageService service.StorageService, validate *validator.Validate) StorageHandler {
	return &StorageHandlerImpl{
		StorageService: storageService,
		Validate:       validate,
	}
}
