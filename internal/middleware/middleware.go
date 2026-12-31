package middleware

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
)

func (middleware *MiddlewareImpl) AuthMiddleware(next echo.HandlerFunc, condition string) echo.HandlerFunc {
	return func(c echo.Context) error {
		authorization := c.Request().Header["Authorization"]

		if len(authorization) <= 0 {
			return res.StatusUnauthorized(c, "missing or malformed jwt.", fmt.Errorf("unauthorized"))
		}

		userToken := strings.Split(authorization[0], " ")

		if len(userToken) <= 1 {
			return res.StatusBadRequest(c, "invalid token.", fmt.Errorf("invalid token"))
		}

		if userToken[0] != "Bearer" {
			return res.StatusBadRequest(c, "invalid token type.", fmt.Errorf("invalid token type"))
		}

		data, err := middleware.JWTService.ExtractToken(userToken[1])

		if err != nil {
			return res.StatusBadRequest(c, "invalid token!", err)
		}

		if condition == "all" {
			if data.Type != "admin" && data.Type != "staff" && data.Type != "user" {
				return res.StatusForbidden(c, "you dont have access!", fmt.Errorf("access forbidden!"))
			}
		}

		if condition == "admin" {
			if data.Type != "admin" {
				return res.StatusForbidden(c, "you dont have access!", fmt.Errorf("access forbidden!"))
			}
		}

		if condition == "staff" {
			if data.Type != "staff" && data.Type != "admin" {
				return res.StatusForbidden(c, "you dont have access!", fmt.Errorf("access forbidden!"))
			}
		}

		if condition == "user" {
			if data.Type != "user" && data.Type != "admin" {
				return res.StatusForbidden(c, "you dont have access!", fmt.Errorf("access forbidden!"))
			}
		}

		if data.Type == "ban" {
			return res.StatusForbidden(c, "your account is banned.", fmt.Errorf("access forbidden!"))
		}

		c.Set("user_id", data.ID)
		c.Set("type", data.Type)
		c.Set("username", data.Username)
		c.Set("create_user", data.CreatedAt.Unix())

		return next(c)
	}
}

func (middleware *MiddlewareImpl) AdminMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return middleware.AuthMiddleware(next, "admin")
}

func (middleware *MiddlewareImpl) StaffMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return middleware.AuthMiddleware(next, "staff")
}

func (middleware *MiddlewareImpl) UserMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return middleware.AuthMiddleware(next, "user")
}

func (middleware *MiddlewareImpl) AllUserMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return middleware.AuthMiddleware(next, "all")
}
