package app

import (
	"github.com/labstack/echo/v4"
	"github.com/go-playground/validator"
	"gorm.io/gorm"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"github.com/yusufUcps/Feruna/internal/pkg/cloudinary"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
	"github.com/yusufUcps/Feruna/internal/middleware"
)

func AppSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAi openai.OpenAi, cloudinaryUploader cloudinary.CloudinaryUploader, jwtService jwt.Jwt, middlewareService middleware.Middleware) {

}