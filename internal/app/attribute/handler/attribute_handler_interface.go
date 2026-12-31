package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/attribute/service"
)

type AttributeHandler interface {
	CreateAttribute(ctx echo.Context) error
	UpdateAttribute(ctx echo.Context) error
	DeleteAttribute(ctx echo.Context) error
	GetAttributeByID(ctx echo.Context) error
	GetAllAttribute(ctx echo.Context) error
}

type AttributeHandlerImpl struct {
	AttributeService service.AttributeService
	Validate         *validator.Validate
}

func NewAttributeHandler(attributeService service.AttributeService, validate *validator.Validate) AttributeHandler {
	return &AttributeHandlerImpl{
		AttributeService: attributeService,
		Validate:         validate,
	}
}
