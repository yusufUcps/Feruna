package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AccountRepositoryImpl) CreateAccount(account *domain.Account) error {
	return r.DB.Create(account).Error
}
