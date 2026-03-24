package internal

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"github.com/yusufUcps/Feruna/internal/pkg/cloudinary"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"github.com/yusufUcps/Feruna/internal/app"
)

func Setup( db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAi openai.OpenAi, cloudinaryUploader cloudinary.CloudinaryUploader, jwtService jwt.Jwt) {
	// Initialize middleware
	middlewareService := middleware.NewMiddleware(jwtService)

	// Initialize application
	app.AppSetup(db, e, validate, openAi, cloudinaryUploader, jwtService, middlewareService)
}