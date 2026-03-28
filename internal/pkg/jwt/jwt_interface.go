package jwt

import (
	"github.com/yusufUcps/Feruna/internal/model/web"

	"github.com/yusufUcps/Feruna/configs"
)

type Jwt interface {
	ExtractToken(tokenString string) (*web.AuthResponse, error)
	GenerateAccessToken(userLoginResponse *web.AuthResponse) (string, error)
	GenerateRefreshToken(userLoginResponse *web.AuthResponse) (string, error)
}

type JwtImpl struct {
	JwtConfig *configs.JwtConfig
}

func NewJwt(jwtConfig *configs.JwtConfig) Jwt {
	return &JwtImpl{
		JwtConfig: jwtConfig,
	}
}
