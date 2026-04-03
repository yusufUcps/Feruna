package itemdex

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/handler"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/routes"
	"github.com/yusufUcps/Feruna/internal/app/item_dex/service"
	"gorm.io/gorm"
)

func ItemDexSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate) {
	itemDexRepository := repository.NewItemDexRepository(db)
	itemDexService := service.NewItemDexService(itemDexRepository)
	itemDexHandler := handler.NewItemDexHandler(itemDexService, validate)
	itemDexRoutes := routes.NewItemDexRoutes(e, itemDexHandler)

	itemDexRoutes.RegisterRoutes()
}
