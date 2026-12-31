package service

import (
	"github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type UserService interface {
	CreateUser(request *web.CreateUserRequest) (*domain.User, error)
	GetAllUser() ([]domain.User, error)
	GetUserByID(userID uint) (*domain.User, error)
	GetUserByUsername(username string) (*domain.User, error)
	CheckUsernameAvailable(username string) (bool, error)
	UpdateUser(userID uint, request *web.UpdateUserRequest) (*domain.User, error)
	UpdateExperience(userID uint, request *web.UpdateExperienceRequest) (*domain.User, error)
	UpdateLevel(userID uint, request *web.UpdateLevelRequest) (*domain.User, error)
}

type UserServiceImpl struct {
	UserRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return &UserServiceImpl{
		UserRepository: userRepository,
	}
}
