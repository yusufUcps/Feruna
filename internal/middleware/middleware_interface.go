package middleware

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
)

type Middleware interface {
	AuthMiddleware(next echo.HandlerFunc, condition string) echo.HandlerFunc
	AdminMiddleware(next echo.HandlerFunc) echo.HandlerFunc
	StaffMiddleware(next echo.HandlerFunc) echo.HandlerFunc
	UserMiddleware(next echo.HandlerFunc) echo.HandlerFunc
	AllUserMiddleware(next echo.HandlerFunc) echo.HandlerFunc
}

type MiddlewareImpl struct {
	JWTService jwt.Jwt
}

func NewMiddleware(jwtService jwt.Jwt) Middleware {
	return &MiddlewareImpl{
		JWTService: jwtService,
	}
}
