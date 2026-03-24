package jwt

import (
	"time"

	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/golang-jwt/jwt/v5"
)

func (j *JwtImpl) GenerateAccessToken(userLoginResponse *web.AuthResponse) (string, error) {
	expireTime := time.Now().Add(time.Hour * 2).Unix()
	claims := jwt.MapClaims{}
	claims["authorized"] = true
	claims["id"] = userLoginResponse.ID
	claims["username"] = userLoginResponse.Username
	claims["email"] = userLoginResponse.Email
	claims["type"] = userLoginResponse.Type
	claims["created_at"] = userLoginResponse.CreatedAt
	claims["exp"] = expireTime

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	validToken, err := token.SignedString([]byte(j.JwtConfig.JwtSecret))
	if err != nil {
		return "", err
	}

	return validToken, nil
}
func (j *JwtImpl) GenerateRefreshToken(userLoginResponse *web.AuthResponse) (string, error) {
	expireTime := time.Now().Add(time.Hour * 24).Unix()
	claims := jwt.MapClaims{}
	claims["authorized"] = true
	claims["id"] = userLoginResponse.ID
	claims["username"] = userLoginResponse.Username
	claims["email"] = userLoginResponse.Email
	claims["type"] = userLoginResponse.Type
	claims["created_at"] = userLoginResponse.CreatedAt
	claims["exp"] = expireTime

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	validToken, err := token.SignedString([]byte(j.JwtConfig.JwtSecret))
	if err != nil {
		return "", err
	}

	return validToken, nil
}