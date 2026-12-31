package service

import (
	"fmt"
	"time"

	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/password"
)

func (s *AccountServiceImpl) Login(request *web.LoginUserRequest) (*web.UserLoginResponse, error) {
	account, err := s.AccountRepository.GetAccountByEmail(request.Email)
	if err != nil {
		return nil, err
	}

	if err := password.ComparePassword(account.Password, request.Password); err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	user, err := s.UserRepository.GetUserByAccountID(account.ID)
	if err != nil {
		return nil, err
	}

	authPayload := &web.AuthResponse{
		ID:        account.ID,
		Username:  user.Username,
		Email:     account.Email,
		Type:      account.Type,
		CreatedAt: time.Unix(account.CreatedAt, 0),
	}

	accessToken, err := s.JWTService.GenerateAccessToken(authPayload)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.JWTService.GenerateRefreshToken(authPayload)
	if err != nil {
		return nil, err
	}

	return &web.UserLoginResponse{
		ID:           account.ID,
		Username:     user.Username,
		Type:         account.Type,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
