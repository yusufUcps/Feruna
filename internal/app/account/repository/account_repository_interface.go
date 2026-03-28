package repository

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/gorm"
)

type AccountRepository interface {
	CreateAccount(account *domain.Account) error
	GetAccountByEmail(email string) (*domain.Account, error)
	CheckEmailAvailable(email string) (bool, error)
}

type AccountRepositoryImpl struct {
	DB *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &AccountRepositoryImpl{
		DB: db,
	}
}
