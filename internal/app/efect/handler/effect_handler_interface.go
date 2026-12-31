package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/efect/service"
)

type EffectHandler interface {
	CreateEffect(ctx echo.Context) error
	UpdateEffect(ctx echo.Context) error
}

type EffectHandlerImpl struct {
	EffectService service.EffectService
	Validate      *validator.Validate
}

func NewEffectHandler(effectService service.EffectService, validate *validator.Validate) EffectHandler {
	return &EffectHandlerImpl{
		EffectService: effectService,
		Validate:      validate,
	}
}
