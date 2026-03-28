package handler

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/user/service"
)

type UserHandler interface {
	CreateUser(ctx echo.Context) error
	GetAllUser(ctx echo.Context) error
	GetUserByID(ctx echo.Context) error
	GetUserByUsername(ctx echo.Context) error
	CheckUsernameAvailable(ctx echo.Context) error
	UpdateUser(ctx echo.Context) error
	UpdateExperience(ctx echo.Context) error
	UpdateLevel(ctx echo.Context) error
}

type UserHandlerImpl struct {
	UserService service.UserService
	Validate    *validator.Validate
}

func NewUserHandler(userService service.UserService, validate *validator.Validate) UserHandler {
	return &UserHandlerImpl{
		UserService: userService,
		Validate:    validate,
	}
}
