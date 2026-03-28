package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *UserServiceImpl) CreateUser(request *web.CreateUserRequest) (*domain.User, error) {
	isAvailable, err := s.UserRepository.CheckUsernameAvailable(request.Username)
	if err != nil {
		return nil, err
	}

	if !isAvailable {
		return nil, fmt.Errorf("username already exists")
	}

	user := &domain.User{
		AccountID:      request.AccountID,
		Username:       request.Username,
		CurrencyPaid:   request.CurrencyPaid,
		CurrencyIngame: request.CurrencyIngame,
		Level:          request.Level,
		Experience:     request.Experience,
		Energy:         request.Energy,
	}

	if user.Level == 0 {
		user.Level = 1
	}

	if user.Energy == 0 {
		user.Energy = 100
	}

	if err := s.UserRepository.CreateUser(user); err != nil {
		return nil, err
	}

	return s.UserRepository.GetUserByID(user.ID)
}
