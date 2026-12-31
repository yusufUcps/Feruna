package skilldex

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yusufUcps/Feruna/internal/app/skill_dex/handler"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/repository"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/routes"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/service"
)

func SkillDexSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate) {
	skillDexRepository := repository.NewSkillDexRepository(db)
	skillDexService := service.NewSkillDexService(skillDexRepository)
	skillDexHandler := handler.NewSkillDexHandler(skillDexService, validate)
	skillDexRoutes := routes.NewSkillDexRoutes(e, skillDexHandler)

	skillDexRoutes.RegisterRoutes()
}
