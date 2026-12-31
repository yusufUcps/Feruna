package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/attribute/handler"
)

type AttributeRoutes interface {
	RegisterRoutes()
}

type AttributeRoutesImpl struct {
	Echo             *echo.Echo
	AttributeHandler handler.AttributeHandler
}

func NewAttributeRoutes(e *echo.Echo, attributeHandler handler.AttributeHandler) AttributeRoutes {
	return &AttributeRoutesImpl{
		Echo:             e,
		AttributeHandler: attributeHandler,
	}
}
