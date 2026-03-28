package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AccountRepositoryImpl) GetAccountByEmail(email string) (*domain.Account, error) {
	var account domain.Account

	if err := r.DB.Where("email = ?", email).First(&account).Error; err != nil {
		return nil, err
	}

	return &account, nil
}
