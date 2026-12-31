package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *UserServiceImpl) UpdateUser(userID uint, request *web.UpdateUserRequest) (*domain.User, error) {
	existingUser, err := s.UserRepository.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if request.Username != nil && *request.Username != existingUser.Username {
		isAvailable, err := s.UserRepository.CheckUsernameAvailable(*request.Username)
		if err != nil {
			return nil, err
		}

		if !isAvailable {
			return nil, fmt.Errorf("username already exists")
		}

		existingUser.Username = *request.Username
	}

	if request.CurrencyPaid != nil {
		existingUser.CurrencyPaid = *request.CurrencyPaid
	}

	if request.CurrencyIngame != nil {
		existingUser.CurrencyIngame = *request.CurrencyIngame
	}

	if request.Level != nil {
		existingUser.Level = *request.Level
	}

	if request.Experience != nil {
		existingUser.Experience = *request.Experience
	}

	if request.Energy != nil {
		existingUser.Energy = *request.Energy
	}

	if err := s.UserRepository.UpdateUser(&domain.User{
		ID:             existingUser.ID,
		Username:       existingUser.Username,
		CurrencyPaid:   existingUser.CurrencyPaid,
		CurrencyIngame: existingUser.CurrencyIngame,
		Level:          existingUser.Level,
		Experience:     existingUser.Experience,
		Energy:         existingUser.Energy,
	}); err != nil {
		return nil, err
	}

	return s.UserRepository.GetUserByID(userID)
}
