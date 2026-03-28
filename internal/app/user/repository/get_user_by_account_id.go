package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) GetUserByAccountID(accountID uint) (*domain.User, error) {
	var user domain.User

	if err := r.DB.Where("account_id = ?", accountID).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
