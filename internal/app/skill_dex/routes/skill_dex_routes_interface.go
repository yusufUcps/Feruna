package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/handler"
)

type SkillDexRoutes interface {
	RegisterRoutes()
}

type SkillDexRoutesImpl struct {
	Echo            *echo.Echo
	SkillDexHandler handler.SkillDexHandler
}

func NewSkillDexRoutes(e *echo.Echo, skillDexHandler handler.SkillDexHandler) SkillDexRoutes {
	return &SkillDexRoutesImpl{
		Echo:            e,
		SkillDexHandler: skillDexHandler,
	}
}
