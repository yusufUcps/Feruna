package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/storage/handler"
)

type StorageRoutes interface {
	RegisterRoutes()
}

type StorageRoutesImpl struct {
	Echo           *echo.Echo
	StorageHandler handler.StorageHandler
}

func NewStorageRoutes(e *echo.Echo, storageHandler handler.StorageHandler) StorageRoutes {
	return &StorageRoutesImpl{
		Echo:           e,
		StorageHandler: storageHandler,
	}
}
