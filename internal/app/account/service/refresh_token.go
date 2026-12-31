package service

import (
	"time"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *AccountServiceImpl) RefreshToken(request *web.AccessTokenRequest) (*web.UserLoginResponse, error) {
	tokenData, err := s.JWTService.ExtractToken(request.RefreshToken)
	if err != nil {
		return nil, err
	}

	account, err := s.AccountRepository.GetAccountByEmail(tokenData.Email)
	if err != nil {
		return nil, err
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
