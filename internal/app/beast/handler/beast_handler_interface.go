package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/beast/service"
)

type BeastHandler interface {
	CreateBeast(ctx echo.Context) error
	UpdateBeast(ctx echo.Context) error
	UpdateBeastExperience(ctx echo.Context) error
	UpdateBeastLevel(ctx echo.Context) error
	UpdateSkill(ctx echo.Context) error
	UpdateSkillExperience(ctx echo.Context) error
	UpdateSkillLevel(ctx echo.Context) error
	DeleteBeast(ctx echo.Context) error
	GetBeastByID(ctx echo.Context) error
	GetMyBeasts(ctx echo.Context) error
}

type BeastHandlerImpl struct {
	BeastService service.BeastService
	Validate     *validator.Validate
}

func NewBeastHandler(beastService service.BeastService, validate *validator.Validate) BeastHandler {
	return &BeastHandlerImpl{
		BeastService: beastService,
		Validate:     validate,
	}
}
