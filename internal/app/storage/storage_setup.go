package storage

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/storage/handler"
	"github.com/yusufUcps/Feruna/internal/app/storage/repository"
	"github.com/yusufUcps/Feruna/internal/app/storage/routes"
	"github.com/yusufUcps/Feruna/internal/app/storage/service"
	"gorm.io/gorm"
)

func StorageSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate) {
	storageRepository := repository.NewStorageRepository(db)
	storageService := service.NewStorageService(storageRepository)
	storageHandler := handler.NewStorageHandler(storageService, validate)
	storageRoutes := routes.NewStorageRoutes(e, storageHandler)

	storageRoutes.RegisterRoutes()
}
