package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user *domain.User) error
	UpdateUser(user *domain.User) error
	UpdateExperience(userID uint, experience int) error
	UpdateLevel(userID uint, level int) error
	GetAllUser() ([]domain.User, error)
	GetUserByID(userID uint) (*domain.User, error)
	GetUserByAccountID(accountID uint) (*domain.User, error)
	GetUserByUsername(username string) (*domain.User, error)
	CheckUsernameAvailable(username string) (bool, error)
}

type UserRepositoryImpl struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{
		DB: db,
	}
}
