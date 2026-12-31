package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex/service"
)

type SkillDexHandler interface {
	CreateSkillDex(ctx echo.Context) error
	UpdateSkillDex(ctx echo.Context) error
	DeleteSkillDex(ctx echo.Context) error
	GetSkillDexByID(ctx echo.Context) error
	GetAllSkillDex(ctx echo.Context) error
}

type SkillDexHandlerImpl struct {
	SkillDexService service.SkillDexService
	Validate        *validator.Validate
}

func NewSkillDexHandler(skillDexService service.SkillDexService, validate *validator.Validate) SkillDexHandler {
	return &SkillDexHandlerImpl{
		SkillDexService: skillDexService,
		Validate:        validate,
	}
}
