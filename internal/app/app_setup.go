package app

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/account"
	"github.com/yusufUcps/Feruna/internal/app/user"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"github.com/yusufUcps/Feruna/internal/pkg/cloudinary"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func AppSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAi openai.OpenAi, cloudinaryUploader cloudinary.CloudinaryUploader, jwtService jwt.Jwt, middlewareService middleware.Middleware) {
	_ = openAi
	_ = cloudinaryUploader
	_ = jwtService

	account.AccountSetup(db, e, validate, jwtService)
	user.UserSetup(db, e, validate, middlewareService)
}
