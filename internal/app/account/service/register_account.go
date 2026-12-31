package service

import (
	"fmt"

	accountRepository "github.com/yusufUcps/Feruna/internal/app/account/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/password"
	"gorm.io/gorm"
)

func (s *AccountServiceImpl) RegisterAccount(request *web.RegisterUserRequest) (*web.RegisterAccountResponse, error) {
	isEmailAvailable, err := s.AccountRepository.CheckEmailAvailable(request.Email)
	if err != nil {
		return nil, err
	}

	if !isEmailAvailable {
		return nil, fmt.Errorf("email already exists")
	}

	isUsernameAvailable, err := s.UserRepository.CheckUsernameAvailable(request.Username)
	if err != nil {
		return nil, err
	}

	if !isUsernameAvailable {
		return nil, fmt.Errorf("username already exists")
	}

	hashedPassword := password.HashPassword(request.Password)

	var response *web.RegisterAccountResponse

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		accountRepoTx := accountRepository.NewAccountRepository(tx)
		userRepoTx := userRepository.NewUserRepository(tx)

		account := &domain.Account{
			Email:    request.Email,
			Password: hashedPassword,
			Type:     "user",
		}

		if err := accountRepoTx.CreateAccount(account); err != nil {
			return err
		}

		user := &domain.User{
			AccountID: account.ID,
			Username:  request.Username,
			Level:     1,
			Energy:    100,
		}

		if err := userRepoTx.CreateUser(user); err != nil {
			return err
		}

		response = &web.RegisterAccountResponse{
			AccountID: account.ID,
			UserID:    user.ID,
			Email:     account.Email,
			Username:  user.Username,
			Type:      account.Type,
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return response, nil
}
