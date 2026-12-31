package jwt

import (
	"fmt"
	"time"

	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/golang-jwt/jwt/v5"
)

func (j *JwtImpl) ExtractToken(tokenString string) (*web.AuthResponse, error) {

	type CustomClaims struct {
		ID        uint      `json:"id"`
		Email     string    `json:"email"`
		Username  string    `json:"username"`
		Type 	  string    `json:"type"`
		CreatedAt time.Time `json:"created_at"`
		jwt.RegisteredClaims
	}

	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.JwtConfig.JwtSecret), nil
	})

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		extractedToken := &web.AuthResponse{
			ID:        claims.ID,
			Username:  claims.Username,
			Email:     claims.Email,
			Type:      claims.Type,
			CreatedAt: claims.CreatedAt,
		}
		return extractedToken, nil
	}

	return nil, fmt.Errorf("Invalid token")

}


